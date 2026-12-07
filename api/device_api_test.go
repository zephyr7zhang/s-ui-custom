package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/alireza0/s-ui/database"
	"github.com/alireza0/s-ui/database/model"
	"github.com/alireza0/s-ui/service"

	"github.com/gin-gonic/gin"
)

func TestDeviceManagementAPIHandlers(t *testing.T) {
	gin.SetMode(gin.TestMode)
	dbPath := filepath.Join(t.TempDir(), "api-test.db")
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

	db := database.GetDB()
	inb := model.Inbound{
		Type:              "vless",
		Tag:               "vless-api",
		Addrs:             json.RawMessage(`[]`),
		OutJson:           json.RawMessage(`{}`),
		Options:           json.RawMessage(`{"listen":"::","listen_port":443}`),
		MaxDevices:        1,
		OverLimitAction:   "invalidate",
		Invalidated:       true,
		InvalidatedAt:     1700000000,
		InvalidatedReason: "device_limit_exceeded:2/1",
	}
	if err := db.Create(&inb).Error; err != nil {
		t.Fatal(err)
	}
	inbIds, _ := json.Marshal([]uint{inb.Id})
	cl := model.Client{
		Enable:   true,
		Name:     "apiuser",
		Config:   json.RawMessage(`{}`),
		Inbounds: inbIds,
		Links:    json.RawMessage(`[]`),
	}
	if err := db.Create(&cl).Error; err != nil {
		t.Fatal(err)
	}
	rec := model.DeviceRecord{
		InboundId:    inb.Id,
		InboundTag:   inb.Tag,
		ClientId:     cl.Id,
		ClientName:   cl.Name,
		DeviceKey:    "sid:slot1|ua:NekoBox",
		Source:       "sub",
		Sid:          "slot1",
		UaFamily:     "NekoBox",
		Ip:           "198.51.100.1",
		FirstSeenAt:  1700000000,
		LastActiveAt: 1700000000,
	}
	if err := db.Create(&rec).Error; err != nil {
		t.Fatal(err)
	}

	svc := &ApiService{}
	r := gin.New()
	r.GET("/api/devices", svc.GetDevices)
	r.GET("/api/deviceLimitLogs", svc.GetDeviceLimitLogs)
	r.POST("/api/restoreInbound", func(c *gin.Context) { svc.RestoreInbound(c, "admin") })
	r.POST("/api/resetDevices", svc.ResetDevices)

	// 1. GET /api/devices?inbound_id=...
	req := httptest.NewRequest(http.MethodGet, "/api/devices?inbound_id="+strconv.Itoa(int(inb.Id)), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var resp Msg
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil || !resp.Success {
		t.Fatalf("GetDevices failed: %s err=%v", w.Body.String(), err)
	}

	// 2. POST /api/restoreInbound
	form := url.Values{}
	form.Set("id", strconv.Itoa(int(inb.Id)))
	req = httptest.NewRequest(http.MethodPost, "/api/restoreInbound", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 on restoreInbound, got %d", w.Code)
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil || !resp.Success {
		t.Fatalf("RestoreInbound failed: %s err=%v", w.Body.String(), err)
	}

	var updatedInb model.Inbound
	db.Where("id = ?", inb.Id).First(&updatedInb)
	if updatedInb.Invalidated {
		t.Fatalf("expected inbound to be restored (invalidated=false)")
	}
	var remaining int64
	db.Model(&model.DeviceRecord{}).Where("inbound_id = ?", inb.Id).Count(&remaining)
	if remaining != 0 {
		t.Fatalf("expected 0 devices after restore, got %d", remaining)
	}

	// 3. GET /api/deviceLimitLogs
	req = httptest.NewRequest(http.MethodGet, "/api/deviceLimitLogs?limit=10", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if !strings.Contains(w.Body.String(), `"action":"restore"`) {
		t.Fatalf("expected restore audit log, got: %s", w.Body.String())
	}
}
