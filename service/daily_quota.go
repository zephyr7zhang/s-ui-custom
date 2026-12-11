package service

import (
	"sync"
	"time"

	"github.com/alireza0/s-ui/core"
	"github.com/alireza0/s-ui/database"
	"github.com/alireza0/s-ui/database/model"
	"gorm.io/gorm"
)

var dailyQuotaConfigMu sync.Mutex

func (s *ConfigService) syncDailyQuotas() error {
	if corePtr == nil || corePtr.ConnTracker() == nil {
		return nil
	}
	dailyQuotaConfigMu.Lock()
	defer dailyQuotaConfigMu.Unlock()
	location, err := s.GetTimeLocation()
	if err != nil {
		return err
	}
	var clients []model.Client
	if err := database.GetDB().Select("id", "name", "daily_limit", "daily_day", "daily_used").
		Find(&clients).Error; err != nil {
		return err
	}
	corePtr.ConnTracker().ConfigureDailyQuotas(clients, location, persistDailyUsage)
	return nil
}

func persistDailyUsage(usages []core.DailyUsage) error {
	return database.GetDB().Transaction(func(tx *gorm.DB) error {
		for _, usage := range usages {
			if err := tx.Model(&model.Client{}).Where("id = ?", usage.ClientID).
				UpdateColumns(map[string]any{"daily_day": usage.Day, "daily_used": usage.Bytes}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func fillDailyUsage(clients []model.Client) {
	if len(clients) == 0 {
		return
	}
	location, err := (&SettingService{}).GetTimeLocation()
	if err != nil {
		location = time.Local
	}
	day := core.DailyQuotaDay(time.Now(), location)
	for i := range clients {
		client := &clients[i]
		if corePtr != nil && corePtr.ConnTracker() != nil {
			if used, ok := corePtr.ConnTracker().DailyUsage(client.Name); ok {
				client.DailyUsed = used
				continue
			}
		}
		if client.DailyDay != day {
			client.DailyUsed = 0
		}
	}
}
