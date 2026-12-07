package sub

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alireza0/s-ui/database"
	"github.com/alireza0/s-ui/database/model"
	"github.com/alireza0/s-ui/service"
)

func setupSubTestDB(t *testing.T) {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "s-ui-sub-test.db")
	if err := database.InitDB(dbPath); err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}
	t.Cleanup(func() {
		if db := database.GetDB(); db != nil {
			if sqlDB, err := db.DB(); err == nil {
				_ = sqlDB.Close()
			}
		}
		(&service.DeviceService{}).Detector().ClearInbound("")
	})
}

// Test 3: Panel QR scan + multiple background auto-refreshes + first connection alignment
// must accurately stay 1 device, while cross-app scan with same sid splits to 2 devices,
// and single-node ?inbound=tag&sid=... returns only that node and tracks only that node.
func TestSubScanRefreshAndFirstConnectAlignment(t *testing.T) {
	setupSubTestDB(t)
	db := database.GetDB()

	inb1 := model.Inbound{
		Type:            "vless",
		Tag:             "vless-main",
		Addrs:           json.RawMessage(`[]`),
		OutJson:         json.RawMessage(`{"type":"vless","tag":"vless-main"}`),
		Options:         json.RawMessage(`{"listen":"::","listen_port":443}`),
		MaxDevices:      3,
		OverLimitAction: "invalidate",
	}
	inb2 := model.Inbound{
		Type:            "hysteria2",
		Tag:             "hy2-aux",
		Addrs:           json.RawMessage(`[]`),
		OutJson:         json.RawMessage(`{"type":"hysteria2","tag":"hy2-aux"}`),
		Options:         json.RawMessage(`{"listen":"::","listen_port":8443}`),
		MaxDevices:      3,
		OverLimitAction: "invalidate",
	}
	if err := db.Create(&inb1).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&inb2).Error; err != nil {
		t.Fatal(err)
	}
	// Disable base64 encode for easy assertion
	_ = db.Create(&model.Setting{Key: "subEncode", Value: "false"}).Error

	inbIds, _ := json.Marshal([]uint{inb1.Id, inb2.Id})
	links, _ := json.Marshal([]map[string]string{
		{"type": "local", "remark": "vless-main", "uri": "vless://uuid1@example.com:443#vless-main"},
		{"type": "local", "remark": "hy2-aux", "uri": "hysteria2://pw@example.com:8443#hy2-aux"},
	})
	cl := model.Client{
		Enable:   true,
		Name:     "user01",
		Config:   json.RawMessage(`{"vless":{"name":"user01","uuid":"11111111-1111-1111-1111-111111111111"},"hysteria2":{"name":"user01","password":"pw"}}`),
		Inbounds: inbIds,
		Links:    links,
	}
	if err := db.Create(&cl).Error; err != nil {
		t.Fatal(err)
	}

	subSvc := &SubService{}
	devSvc := &service.DeviceService{}

	// 1. First scan on Android NekoBox with sid=abcd1234
	out, _, err := subSvc.GetSubsWithMeta("user01", SubRequestMeta{
		Sid:       "abcd1234",
		UserAgent: "NekoBox/Android/1.3.4",
		RemoteIP:  "198.51.100.1",
	})
	if err != nil || out == nil || !strings.Contains(*out, "vless-main") || !strings.Contains(*out, "hy2-aux") {
		t.Fatalf("unexpected sub output: %v err=%v", out, err)
	}

	// 2. Background auto-refresh 5 times (even across IP/version updates!) with same sid & NekoBox family
	for i := 2; i <= 6; i++ {
		_, _, err := subSvc.GetSubsWithMeta("user01", SubRequestMeta{
			Sid:       "abcd1234",
			UserAgent: "NekoBox/Android/1.3.8",
			RemoteIP:  "203.0.113." + string(rune('0'+i)),
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	clientCounts, _ := devSvc.GetClientDeviceCounts(db)
	if clientCounts["user01"] != 1 {
		t.Fatalf("expected 1 device after scan + 5 auto-refreshes, got %d", clientCounts["user01"])
	}

	// 3. First proxy connection on vless-main binds existing scan record without incrementing count!
	_, _, err = devSvc.RecordConcurrentObservation(db, "vless-main", "user01", 1, []service.ObservedIP{
		{Norm: "198.51.100.1", Raw: "198.51.100.1", LastActiveSec: 2000},
	}, 2000)
	if err != nil {
		t.Fatal(err)
	}
	var inb1Count int64
	db.Model(&model.DeviceRecord{}).Where("inbound_id = ?", inb1.Id).Count(&inb1Count)
	if inb1Count != 1 {
		t.Fatalf("expected scan + first connect to remain 1 device on vless-main, got %d", inb1Count)
	}

	// 4. Same screenshot sid=abcd1234 scanned by desktop Clash/v2rayN => splits into 2 devices!
	_, _, err = subSvc.GetSubsWithMeta("user01", SubRequestMeta{
		Sid:       "abcd1234",
		UserAgent: "v2rayN/6.60",
		RemoteIP:  "198.51.100.99",
	})
	if err != nil {
		t.Fatal(err)
	}
	clientCounts, _ = devSvc.GetClientDeviceCounts(db)
	if clientCounts["user01"] != 2 {
		t.Fatalf("expected 2 devices after cross-platform scan with same sid, got %d", clientCounts["user01"])
	}

	// 5. Single-node tracked QR (?inbound=hy2-aux&sid=single99) returns only hy2-aux and only increments hy2-aux!
	singleOut, _, err := subSvc.GetSubsWithMeta("user01", SubRequestMeta{
		InboundTag: "hy2-aux",
		Sid:        "single99",
		UserAgent:  "NekoBox/Android/1.3.4",
		RemoteIP:   "203.0.113.55",
	})
	if err != nil || singleOut == nil || strings.Contains(*singleOut, "vless-main") || !strings.Contains(*singleOut, "hy2-aux") {
		t.Fatalf("unexpected single-node output: %v err=%v", singleOut, err)
	}
	db.Model(&model.DeviceRecord{}).Where("inbound_id = ?", inb1.Id).Count(&inb1Count)
	var inb2Count int64
	db.Model(&model.DeviceRecord{}).Where("inbound_id = ?", inb2.Id).Count(&inb2Count)
	if inb1Count != 2 || inb2Count != 3 {
		t.Fatalf("expected inb1=2, inb2=3 after single-node scan on hy2-aux, got inb1=%d inb2=%d", inb1Count, inb2Count)
	}

	// 6. x-hwid header deduplication across different sid values on vless-main (2 -> 3, not 4!)
	for _, slot := range []string{"hwidSlot1", "hwidSlot2", "hwidSlot3"} {
		_, _, err = subSvc.GetSubsWithMeta("user01", SubRequestMeta{
			InboundTag: "vless-main",
			Sid:        slot,
			Hwid:       "DEV-HWID-001",
			UserAgent:  "NekoBox/Android/1.3.4",
			RemoteIP:   "198.51.100.77",
		})
		if err != nil {
			t.Fatalf("unexpected error on x-hwid slot %s: %v", slot, err)
		}
	}
	db.Model(&model.DeviceRecord{}).Where("inbound_id = ?", inb1.Id).Count(&inb1Count)
	if inb1Count != 3 {
		t.Fatalf("expected vless-main to deduplicate x-hwid across 3 sids to count=3, got %d", inb1Count)
	}

	// 7. Adding 4th unique device on hy2-aux (max_devices=3) triggers auto-invalidation
	_, _, err = subSvc.GetSubsWithMeta("user01", SubRequestMeta{
		InboundTag: "hy2-aux",
		Sid:        "overflowSlot",
		UserAgent:  "Shadowrocket/2.2",
		RemoteIP:   "198.51.100.88",
	})
	if err != ErrInboundUnavailable {
		t.Fatalf("expected ErrInboundUnavailable when 4th device exceeds max_devices=3, got %v", err)
	}
	var hy2Check model.Inbound
	db.Where("id = ?", inb2.Id).First(&hy2Check)
	if !hy2Check.Invalidated {
		t.Fatalf("expected hy2-aux to be auto-invalidated when 4th device exceeded max_devices=3")
	}

	// Now multi-node sub should ONLY return vless-main and omit invalidated hy2-aux
	multiOut, _, err := subSvc.GetSubsWithMeta("user01", SubRequestMeta{
		Sid:       "abcd1234",
		UserAgent: "NekoBox/Android/1.3.4",
		RemoteIP:  "198.51.100.1",
	})
	if err != nil || multiOut == nil {
		t.Fatalf("multi-node sub failed: %v", err)
	}
	if strings.Contains(*multiOut, "hy2-aux") || !strings.Contains(*multiOut, "vless-main") {
		t.Fatalf("expected invalidated hy2-aux to be omitted and vless-main kept, got: %s", *multiOut)
	}

	// Explicit single-node request for invalidated hy2-aux should return ErrInboundUnavailable
	_, _, err = subSvc.GetSubsWithMeta("user01", SubRequestMeta{
		InboundTag: "hy2-aux",
		Sid:        "any",
		UserAgent:  "NekoBox/Android/1.3.4",
		RemoteIP:   "198.51.100.1",
	})
	if err != ErrInboundUnavailable {
		t.Fatalf("expected ErrInboundUnavailable for invalidated inbound, got %v", err)
	}
}
