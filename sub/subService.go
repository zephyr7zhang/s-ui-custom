package sub

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/alireza0/s-ui/database"
	"github.com/alireza0/s-ui/database/model"
	"github.com/alireza0/s-ui/service"
	"github.com/alireza0/s-ui/util"
)

var ErrInboundUnavailable = errors.New("inbound unavailable or invalidated")

type SubRequestMeta struct {
	InboundTag string
	Sid        string
	Hwid       string
	UserAgent  string
	RemoteIP   string
	SkipTrack  bool
}

type SubService struct {
	service.SettingService
	LinkService
}

func (s *SubService) prepareClientAndTrack(subId string, meta SubRequestMeta) (*model.Client, []*model.Inbound, map[string]bool, error) {
	db := database.GetDB()
	client, err := s.getClientBySubId(subId)
	if err != nil {
		return nil, nil, nil, err
	}

	var clientInbounds []uint
	if len(client.Inbounds) > 0 {
		_ = json.Unmarshal(client.Inbounds, &clientInbounds)
	}

	var activeInbounds []model.Inbound
	if len(clientInbounds) > 0 {
		q := db.Model(model.Inbound{}).Preload("Tls").Where("id IN ? AND invalidated = false", clientInbounds)
		if meta.InboundTag != "" {
			q = q.Where("tag = ?", meta.InboundTag)
		}
		if err := q.Find(&activeInbounds).Error; err != nil {
			return nil, nil, nil, err
		}
	}

	if meta.InboundTag != "" && len(activeInbounds) == 0 {
		return nil, nil, nil, ErrInboundUnavailable
	}

	if !meta.SkipTrack && len(activeInbounds) > 0 {
		deviceSvc := &service.DeviceService{}
		exceedIds, trackErr := deviceSvc.RecordSubAccess(db, service.SubDeviceInput{
			Client:    client,
			Inbounds:  activeInbounds,
			Sid:       meta.Sid,
			Hwid:      meta.Hwid,
			UserAgent: meta.UserAgent,
			RemoteIP:  meta.RemoteIP,
		})
		if trackErr != nil {
			return nil, nil, nil, trackErr
		}
		if len(exceedIds) > 0 {
			for _, id := range exceedIds {
				if err := deviceSvc.EnforceInboundOverLimit(db, id); err != nil {
					return nil, nil, nil, err
				}
			}
			// Re-fetch remaining non-invalidated inbounds after enforcement
			activeInbounds = nil
			if len(clientInbounds) > 0 {
				q := db.Model(model.Inbound{}).Preload("Tls").Where("id IN ? AND invalidated = false", clientInbounds)
				if meta.InboundTag != "" {
					q = q.Where("tag = ?", meta.InboundTag)
				}
				if err := q.Find(&activeInbounds).Error; err != nil {
					return nil, nil, nil, err
				}
			}
			if meta.InboundTag != "" && len(activeInbounds) == 0 {
				return nil, nil, nil, ErrInboundUnavailable
			}
		}
	}

	allowedTags := make(map[string]bool, len(activeInbounds))
	ptrs := make([]*model.Inbound, 0, len(activeInbounds))
	for i := range activeInbounds {
		allowedTags[activeInbounds[i].Tag] = true
		ptrs = append(ptrs, &activeInbounds[i])
	}
	return client, ptrs, allowedTags, nil
}

func (s *SubService) GetSubs(subId string) (*string, []string, error) {
	return s.GetSubsWithMeta(subId, SubRequestMeta{SkipTrack: true})
}

func (s *SubService) GetSubsWithMeta(subId string, meta SubRequestMeta) (*string, []string, error) {
	client, _, allowedTags, err := s.prepareClientAndTrack(subId, meta)
	if err != nil {
		return nil, nil, err
	}

	clientInfo := ""
	subShowInfo, _ := s.SettingService.GetSubShowInfo()
	if subShowInfo {
		clientInfo = s.getClientInfo(client)
	}

	linksArray := s.LinkService.GetLinksFiltered(&client.Links, "all", clientInfo, allowedTags, meta.InboundTag)
	result := strings.Join(linksArray, "\n")

	headers := s.getClientHeaders(client)

	subEncode, _ := s.SettingService.GetSubEncode()
	if subEncode {
		result = base64.StdEncoding.EncodeToString([]byte(result))
	}

	return &result, headers, nil
}

func (j *SubService) getClientBySubId(subId string) (*model.Client, error) {
	db := database.GetDB()
	client := &model.Client{}
	err := db.Model(model.Client{}).Where("enable = true and name = ?", subId).First(client).Error
	if err != nil {
		return nil, err
	}
	return client, nil
}

func (s *SubService) getClientHeaders(client *model.Client) []string {
	updateInterval, _ := s.SettingService.GetSubUpdates()
	return util.GetHeaders(client, updateInterval)
}

func (s *SubService) getClientInfo(c *model.Client) string {
	now := time.Now().Unix()

	var result []string
	if vol := c.Volume - (c.Up + c.Down); vol > 0 {
		result = append(result, fmt.Sprintf("%s%s", s.formatTraffic(vol), "📊"))
	}
	if c.Expiry > 0 {
		result = append(result, fmt.Sprintf("%d%s⏳", (c.Expiry-now)/86400, "Days"))
	}
	if len(result) > 0 {
		return " " + strings.Join(result, " ")
	} else {
		return " ♾"
	}
}

func (s *SubService) formatTraffic(trafficBytes int64) string {
	if trafficBytes < 1024 {
		return fmt.Sprintf("%.2fB", float64(trafficBytes)/float64(1))
	} else if trafficBytes < (1024 * 1024) {
		return fmt.Sprintf("%.2fKB", float64(trafficBytes)/float64(1024))
	} else if trafficBytes < (1024 * 1024 * 1024) {
		return fmt.Sprintf("%.2fMB", float64(trafficBytes)/float64(1024*1024))
	} else if trafficBytes < (1024 * 1024 * 1024 * 1024) {
		return fmt.Sprintf("%.2fGB", float64(trafficBytes)/float64(1024*1024*1024))
	} else if trafficBytes < (1024 * 1024 * 1024 * 1024 * 1024) {
		return fmt.Sprintf("%.2fTB", float64(trafficBytes)/float64(1024*1024*1024*1024))
	} else {
		return fmt.Sprintf("%.2fEB", float64(trafficBytes)/float64(1024*1024*1024*1024*1024))
	}
}
