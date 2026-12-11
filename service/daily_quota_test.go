package service

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/alireza0/s-ui/core"
	"github.com/alireza0/s-ui/database"
	"github.com/alireza0/s-ui/database/model"
)

func TestDailyQuotaSettingsAndUsageSurviveClientEdits(t *testing.T) {
	setupTestDB(t)
	db := database.GetDB()
	clients := &ClientService{}
	data := []byte(`{"name":"alice","enable":true,"inbounds":[],"config":{},"links":[],"daily_limit":5368709120,"daily_used":100}`)
	if _, err := clients.Save(db, "new", data, ""); err != nil {
		t.Fatal(err)
	}
	var client model.Client
	if err := db.First(&client, "name = ?", "alice").Error; err != nil {
		t.Fatal(err)
	}
	if client.DailyLimit != 5368709120 || client.DailyUsed != 0 {
		t.Fatalf("unexpected new client quota: limit=%d used=%d", client.DailyLimit, client.DailyUsed)
	}

	loc, err := (&SettingService{}).GetTimeLocation()
	if err != nil {
		t.Fatal(err)
	}
	today := core.DailyQuotaDay(time.Now(), loc)
	if err := persistDailyUsage([]core.DailyUsage{{ClientID: client.Id, Day: today, Bytes: 123}}); err != nil {
		t.Fatal(err)
	}

	client.Desc = "edited while online"
	client.DailyUsed = 456
	data, err = json.Marshal(client)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := clients.Save(db, "edit", data, ""); err != nil {
		t.Fatal(err)
	}

	var olderClient map[string]json.RawMessage
	if err := json.Unmarshal(data, &olderClient); err != nil {
		t.Fatal(err)
	}
	delete(olderClient, "daily_limit")
	data, err = json.Marshal(olderClient)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := clients.Save(db, "edit", data, ""); err != nil {
		t.Fatal(err)
	}

	all, err := clients.GetAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(*all) != 1 || (*all)[0].DailyLimit != 5368709120 || (*all)[0].DailyUsed != 123 {
		t.Fatalf("unexpected quota after edit: %+v", *all)
	}
}
