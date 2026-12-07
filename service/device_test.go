package service

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/alireza0/s-ui/core"
	"github.com/alireza0/s-ui/database"
	"github.com/alireza0/s-ui/database/model"
)

func setupTestDB(t *testing.T) string {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "s-ui-test.db")
	if err := database.InitDB(dbPath); err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}
	t.Cleanup(func() {
		if db := database.GetDB(); db != nil {
			if sqlDB, err := db.DB(); err == nil {
				_ = sqlDB.Close()
			}
		}
		defaultDetector.ClearInbound("")
	})
	return dbPath
}

func seedTestInboundAndClient(t *testing.T, tag string, maxDevices int, action string, clientName string) (model.Inbound, model.Client) {
	t.Helper()
	db := database.GetDB()
	inb := model.Inbound{
		Type:            "vless",
		Tag:             tag,
		Addrs:           json.RawMessage(`[]`),
		OutJson:         json.RawMessage(`{"type":"vless","tag":"` + tag + `"}`),
		Options:         json.RawMessage(`{"listen":"::","listen_port":443}`),
		MaxDevices:      maxDevices,
		OverLimitAction: action,
	}
	if err := db.Create(&inb).Error; err != nil {
		t.Fatalf("create inbound failed: %v", err)
	}
	inbIds, _ := json.Marshal([]uint{inb.Id})
	links, _ := json.Marshal([]map[string]string{
		{"type": "local", "remark": tag, "uri": "vless://uuid@example.com:443#" + tag},
	})
	cl := model.Client{
		Enable:   true,
		Name:     clientName,
		Config:   json.RawMessage(`{"vless":{"name":"` + clientName + `","uuid":"11111111-1111-1111-1111-111111111111"}}`),
		Inbounds: inbIds,
		Links:    links,
	}
	if err := db.Create(&cl).Error; err != nil {
		t.Fatalf("create client failed: %v", err)
	}
	return inb, cl
}

// Test 1: Single mobile device rapidly switching 5 different IPv4s and multiple same-/64 IPv6s
// (non-concurrent sequential switching) must ALWAYS stay at 1 device and never trigger over-limit.
func TestSingleDeviceFrequentNetworkSwitches(t *testing.T) {
	setupTestDB(t)
	db := database.GetDB()
	inb, _ := seedTestInboundAndClient(t, "vless-switch", 1, "delete", "alice")

	detector := NewDeviceDetector(DefaultDeviceDetectorConfig())
	svc := &DeviceService{}

	// Simulate 5 sequential IPv4 switches + 3 same-/64 IPv6 privacy addresses across time
	// with realistic handoff intervals (each previous IP stops sending before/at handoff).
	type step struct {
		ip string
		t0 int64
		t1 int64
	}
	steps := []step{
		{"198.51.100.1", 1000, 1020},
		{"198.51.100.2", 1021, 1045},
		{"198.51.100.3", 1046, 1070},
		{"2001:db8:10:20:aaaa::1", 1071, 1090},
		{"2001:db8:10:20:bbbb::2", 1091, 1110}, // same /64 as previous!
		{"2001:db8:10:20:cccc::3", 1111, 1130}, // same /64 as previous!
		{"203.0.113.4", 1131, 1160},
		{"203.0.113.5", 1161, 1200},
	}

	for _, st := range steps {
		norm, raw := core.NormalizeIPString(st.ip)
		for now := st.t0; now <= st.t1; now += 5 {
			obs := detector.Evaluate([]core.PeerActivity{{
				Inbound:       inb.Tag,
				User:          "alice",
				NormalizedIP:  norm,
				RawIP:         raw,
				LastActiveSec: now,
				ActiveConns:   1,
			}}, now)
			for _, o := range obs {
				enforceId, _, err := svc.RecordConcurrentObservation(db, o.Inbound, o.User, o.ConfirmedCount, o.ActiveIPs, now)
				if err != nil {
					t.Fatalf("RecordConcurrentObservation err: %v", err)
				}
				if enforceId > 0 {
					t.Fatalf("false positive enforcement triggered at t=%d for ip=%s", now, st.ip)
				}
			}
		}
	}

	// Verify inbound was NOT deleted/invalidated and device count is strictly 1.
	var gotInb model.Inbound
	if err := db.Where("id = ?", inb.Id).First(&gotInb).Error; err != nil {
		t.Fatalf("inbound should still exist, got err: %v", err)
	}
	var count int64
	db.Model(&model.DeviceRecord{}).Where("inbound_id = ?", inb.Id).Count(&count)
	if count != 1 {
		t.Fatalf("expected exactly 1 device record after 8 network switches, got %d", count)
	}
}

// Test 2: NekoBox offline QR sharing to 2nd and 3rd devices from distinct public IPs
// concurrently active => permanently records 2 and 3 devices in SQLite across disconnect/restart.
func TestConcurrentSharingPersistentDeviceCount(t *testing.T) {
	dbPath := setupTestDB(t)
	db := database.GetDB()
	inb, _ := seedTestInboundAndClient(t, "vless-share", 0, "invalidate", "bob")

	detector := NewDeviceDetector(DefaultDeviceDetectorConfig())
	svc := &DeviceService{}

	// Phase A: Device 1 active alone [100..130] -> 1 device
	for now := int64(100); now <= 130; now += 5 {
		obs := detector.Evaluate([]core.PeerActivity{
			{Inbound: inb.Tag, User: "bob", NormalizedIP: "198.51.100.10", RawIP: "198.51.100.10", LastActiveSec: now, ActiveConns: 1},
		}, now)
		for _, o := range obs {
			if _, _, err := svc.RecordConcurrentObservation(db, o.Inbound, o.User, o.ConfirmedCount, o.ActiveIPs, now); err != nil {
				t.Fatal(err)
			}
		}
	}

	var count int64
	db.Model(&model.DeviceRecord{}).Where("inbound_id = ?", inb.Id).Count(&count)
	if count != 1 {
		t.Fatalf("expected 1 device in phase A, got %d", count)
	}

	// Phase B: Device 1 + Device 2 concurrently active [135..165] (>= 25s overlap) -> 2 devices
	for now := int64(135); now <= 165; now += 5 {
		obs := detector.Evaluate([]core.PeerActivity{
			{Inbound: inb.Tag, User: "bob", NormalizedIP: "198.51.100.10", RawIP: "198.51.100.10", LastActiveSec: now, ActiveConns: 1},
			{Inbound: inb.Tag, User: "bob", NormalizedIP: "203.0.113.20", RawIP: "203.0.113.20", LastActiveSec: now, ActiveConns: 1},
		}, now)
		for _, o := range obs {
			if _, _, err := svc.RecordConcurrentObservation(db, o.Inbound, o.User, o.ConfirmedCount, o.ActiveIPs, now); err != nil {
				t.Fatal(err)
			}
		}
	}

	db.Model(&model.DeviceRecord{}).Where("inbound_id = ?", inb.Id).Count(&count)
	if count != 2 {
		t.Fatalf("expected 2 devices in phase B, got %d", count)
	}

	// Phase C: All 3 devices concurrently active [170..200] -> 3 devices
	for now := int64(170); now <= 200; now += 5 {
		obs := detector.Evaluate([]core.PeerActivity{
			{Inbound: inb.Tag, User: "bob", NormalizedIP: "198.51.100.10", RawIP: "198.51.100.10", LastActiveSec: now, ActiveConns: 1},
			{Inbound: inb.Tag, User: "bob", NormalizedIP: "203.0.113.20", RawIP: "203.0.113.20", LastActiveSec: now, ActiveConns: 1},
			{Inbound: inb.Tag, User: "bob", NormalizedIP: "2001:db8:99:88::/64", RawIP: "2001:db8:99:88::1", LastActiveSec: now, ActiveConns: 1},
		}, now)
		for _, o := range obs {
			if _, _, err := svc.RecordConcurrentObservation(db, o.Inbound, o.User, o.ConfirmedCount, o.ActiveIPs, now); err != nil {
				t.Fatal(err)
			}
		}
	}

	db.Model(&model.DeviceRecord{}).Where("inbound_id = ?", inb.Id).Count(&count)
	if count != 3 {
		t.Fatalf("expected 3 devices in phase C, got %d", count)
	}

	// Phase D: All devices disconnect and panel restarts (new detector + re-open DB) -> still 3!
	if sqlDB, err := db.DB(); err == nil {
		_ = sqlDB.Close()
	}
	if err := database.InitDB(dbPath); err != nil {
		t.Fatalf("re-open DB failed: %v", err)
	}
	db2 := database.GetDB()
	var persisted int64
	db2.Model(&model.DeviceRecord{}).Where("inbound_id = ?", inb.Id).Count(&persisted)
	if persisted != 3 {
		t.Fatalf("expected 3 devices persisted across restart, got %d", persisted)
	}

	clientCounts, err := svc.GetClientDeviceCounts(db2)
	if err != nil {
		t.Fatal(err)
	}
	if clientCounts["bob"] != 3 {
		t.Fatalf("expected client bob device count = 3, got %d", clientCounts["bob"])
	}
}

// Test 4: MaxDevices = 2, 3rd device triggers both "invalidate" (survives restart, restorable)
// and "delete" (physically removes inbound, cleans client refs, writes audit log).
func TestOverLimitInvalidateAndDeleteModes(t *testing.T) {
	dbPath := setupTestDB(t)
	db := database.GetDB()
	svc := &DeviceService{}
	is := &InboundService{}

	// --- Mode 1: invalidate ---
	inbInv, _ := seedTestInboundAndClient(t, "hy2-limit", 2, "invalidate", "carol")

	// 2 devices via sub scan
	exceedIds, err := svc.RecordSubAccess(db, SubDeviceInput{
		Client:    &model.Client{Id: 1, Name: "carol"},
		Inbounds:  []model.Inbound{inbInv},
		Sid:       "slotA",
		UserAgent: "NekoBox/Android/1.3.4",
		RemoteIP:  "198.51.100.1",
		NowSec:    1000,
	})
	if err != nil || len(exceedIds) != 0 {
		t.Fatalf("unexpected exceed on 1st device: exceedIds=%v err=%v", exceedIds, err)
	}
	exceedIds, err = svc.RecordSubAccess(db, SubDeviceInput{
		Client:    &model.Client{Id: 1, Name: "carol"},
		Inbounds:  []model.Inbound{inbInv},
		Sid:       "slotA",
		UserAgent: "v2rayN/6.50",
		RemoteIP:  "198.51.100.2",
		NowSec:    1010,
	})
	if err != nil || len(exceedIds) != 0 {
		t.Fatalf("unexpected exceed on 2nd device: exceedIds=%v err=%v", exceedIds, err)
	}

	// 3rd device triggers exceed!
	exceedIds, err = svc.RecordSubAccess(db, SubDeviceInput{
		Client:    &model.Client{Id: 1, Name: "carol"},
		Inbounds:  []model.Inbound{inbInv},
		Sid:       "slotB",
		UserAgent: "ClashVerge/2.0",
		RemoteIP:  "203.0.113.3",
		NowSec:    1020,
	})
	if err != nil || len(exceedIds) != 1 || exceedIds[0] != inbInv.Id {
		t.Fatalf("expected exceed for inbound %d on 3rd device, got %v err=%v", inbInv.Id, exceedIds, err)
	}
	if err := svc.EnforceInboundOverLimit(db, inbInv.Id); err != nil {
		t.Fatalf("EnforceInboundOverLimit invalidate failed: %v", err)
	}

	var refreshed model.Inbound
	if err := db.Where("id = ?", inbInv.Id).First(&refreshed).Error; err != nil {
		t.Fatal(err)
	}
	if !refreshed.Invalidated {
		t.Fatalf("expected inbound to be invalidated")
	}

	// Simulate panel restart: GetAllConfig MUST skip invalidated inbound!
	if sqlDB, err := db.DB(); err == nil {
		_ = sqlDB.Close()
	}
	if err := database.InitDB(dbPath); err != nil {
		t.Fatal(err)
	}
	db = database.GetDB()
	configs, err := is.GetAllConfig(db)
	if err != nil {
		t.Fatal(err)
	}
	if len(configs) != 0 {
		t.Fatalf("expected 0 active inbound configs after restart while invalidated, got %d", len(configs))
	}

	// Restore inbound: clears devices, lifts invalidation, appears in GetAllConfig again!
	if err := svc.RestoreInbound(db, inbInv.Id, "admin"); err != nil {
		t.Fatalf("RestoreInbound failed: %v", err)
	}
	configs, err = is.GetAllConfig(db)
	if err != nil {
		t.Fatal(err)
	}
	if len(configs) != 1 {
		t.Fatalf("expected 1 active inbound config after restore, got %d", len(configs))
	}
	var devCountAfterRestore int64
	db.Model(&model.DeviceRecord{}).Where("inbound_id = ?", inbInv.Id).Count(&devCountAfterRestore)
	if devCountAfterRestore != 0 {
		t.Fatalf("expected 0 devices after restore, got %d", devCountAfterRestore)
	}

	// --- Mode 2: delete ---
	inbDel, clientDel := seedTestInboundAndClient(t, "vless-del", 2, "delete", "dave")
	for i := 1; i <= 3; i++ {
		exceedIds, err := svc.RecordSubAccess(db, SubDeviceInput{
			Client:    &clientDel,
			Inbounds:  []model.Inbound{inbDel},
			Sid:       fmt.Sprintf("slot-%d", i),
			UserAgent: "NekoBox/1.3.5",
			RemoteIP:  fmt.Sprintf("198.51.100.%d", i),
			NowSec:    2000 + int64(i),
		})
		if err != nil {
			t.Fatal(err)
		}
		if i == 3 {
			if len(exceedIds) != 1 {
				t.Fatalf("expected exceed on 3rd device for delete mode")
			}
			if err := svc.EnforceInboundOverLimit(db, inbDel.Id); err != nil {
				t.Fatal(err)
			}
		}
	}

	// Verify inbound row is completely deleted
	var inbExists int64
	db.Model(&model.Inbound{}).Where("id = ?", inbDel.Id).Count(&inbExists)
	if inbExists != 0 {
		t.Fatalf("expected deleted inbound to be removed from DB, found %d", inbExists)
	}
	// Verify client's inbounds & local links were cleaned up
	var updatedClient model.Client
	db.Where("id = ?", clientDel.Id).First(&updatedClient)
	var remainingInbounds []uint
	_ = json.Unmarshal(updatedClient.Inbounds, &remainingInbounds)
	if len(remainingInbounds) != 0 {
		t.Fatalf("expected client inbounds to be cleaned up, got %v", remainingInbounds)
	}
	// Verify audit log recorded the deletion with device evidence
	logs, err := svc.GetLimitLogs(db, 20)
	if err != nil {
		t.Fatal(err)
	}
	foundDeleteLog := false
	for _, lg := range logs {
		if lg.InboundTag == "vless-del" && lg.Action == "delete" && lg.DeviceCount == 3 && lg.MaxDevices == 2 {
			foundDeleteLog = true
			break
		}
	}
	if !foundDeleteLog {
		t.Fatalf("expected delete audit log in device_limit_logs, got: %+v", logs)
	}

	// Verify Inbound.MarshalJSON omits custom panel fields so sing-box config remains clean
	var checkInb model.Inbound
	err = checkInb.UnmarshalJSON([]byte(`{"id":10,"type":"vless","tag":"test-clean","listen":"::","listen_port":443,"max_devices":2,"over_limit_action":"delete","invalidated":true}`))
	if err != nil {
		t.Fatalf("UnmarshalJSON failed: %v", err)
	}
	if checkInb.MaxDevices != 2 || checkInb.OverLimitAction != "delete" || !checkInb.Invalidated {
		t.Fatalf("parsed device limit fields mismatch: %+v", checkInb)
	}
	sbBytes, err := checkInb.MarshalJSON()
	if err != nil {
		t.Fatalf("MarshalJSON failed: %v", err)
	}
	var sbMap map[string]interface{}
	if err := json.Unmarshal(sbBytes, &sbMap); err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{"max_devices", "over_limit_action", "invalidated", "invalidated_at", "invalidated_reason"} {
		if _, exists := sbMap[forbidden]; exists {
			t.Fatalf("sing-box MarshalJSON leaked custom field %q", forbidden)
		}
	}
}
