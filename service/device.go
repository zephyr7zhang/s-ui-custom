package service

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/alireza0/s-ui/core"
	"github.com/alireza0/s-ui/database"
	"github.com/alireza0/s-ui/database/model"
	"github.com/alireza0/s-ui/logger"

	"gorm.io/gorm"
)

const (
	DefaultActiveWindowSec   int64 = 60
	DefaultEpisodeGapSec     int64 = 35
	DefaultOverlapConfirmSec int64 = 25
	DefaultHeartbeatWriteSec int64 = 15
	DefaultMonitorSweepSec         = 5 * time.Second
)

type DeviceDetectorConfig struct {
	ActiveWindowSec   int64
	EpisodeGapSec     int64
	OverlapConfirmSec int64
}

func DefaultDeviceDetectorConfig() DeviceDetectorConfig {
	return DeviceDetectorConfig{
		ActiveWindowSec:   DefaultActiveWindowSec,
		EpisodeGapSec:     DefaultEpisodeGapSec,
		OverlapConfirmSec: DefaultOverlapConfirmSec,
	}
}

type episodeKey struct {
	Inbound      string
	User         string
	NormalizedIP string
}

type ipEpisode struct {
	RawIP    string
	StartSec int64
	EndSec   int64
}

type pairKey struct {
	Inbound string
	User    string
}

type ObservedIP struct {
	Norm          string
	Raw           string
	LastActiveSec int64
}

type PairObservation struct {
	Inbound        string
	User           string
	ConfirmedCount int
	ActiveIPs      []ObservedIP
}

// DeviceDetector tracks active normalized IPs per (inbound, user) using a
// sliding activity window and exact interval overlap confirmation so single-device
// network switches (Wi-Fi <-> 5G or IPv6 privacy address churn) do not false-trigger.
type DeviceDetector struct {
	mu       sync.Mutex
	cfg      DeviceDetectorConfig
	episodes map[episodeKey]*ipEpisode
}

func NewDeviceDetector(cfg DeviceDetectorConfig) *DeviceDetector {
	if cfg.ActiveWindowSec <= 0 {
		cfg.ActiveWindowSec = DefaultActiveWindowSec
	}
	if cfg.EpisodeGapSec <= 0 {
		cfg.EpisodeGapSec = DefaultEpisodeGapSec
	}
	if cfg.OverlapConfirmSec <= 0 {
		cfg.OverlapConfirmSec = DefaultOverlapConfirmSec
	}
	return &DeviceDetector{
		cfg:      cfg,
		episodes: make(map[episodeKey]*ipEpisode),
	}
}

func (d *DeviceDetector) ClearInbound(inboundTag string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for k := range d.episodes {
		if inboundTag == "" || k.Inbound == inboundTag {
			delete(d.episodes, k)
		}
	}
}

func (d *DeviceDetector) ClearClient(clientName string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for k := range d.episodes {
		if k.User == clientName {
			delete(d.episodes, k)
		}
	}
}

func (d *DeviceDetector) ClearPair(inboundTag string, clientName string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for k := range d.episodes {
		if (inboundTag == "" || k.Inbound == inboundTag) && (clientName == "" || k.User == clientName) {
			delete(d.episodes, k)
		}
	}
}

// IsPeerOnline checks whether the given normalized IP is currently active for (inboundTag, user).
func (d *DeviceDetector) IsPeerOnline(inboundTag string, user string, normIP string, nowSec int64) bool {
	if normIP == "" || inboundTag == "" {
		return false
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	ep, ok := d.episodes[episodeKey{Inbound: inboundTag, User: user, NormalizedIP: normIP}]
	if !ok {
		return false
	}
	return nowSec-ep.EndSec <= d.cfg.ActiveWindowSec
}

// OnlineCounts returns active peer counts grouped by inboundTag and by clientName.
func (d *DeviceDetector) OnlineCounts(nowSec int64) (map[string]int64, map[string]int64) {
	d.mu.Lock()
	defer d.mu.Unlock()
	byInbound := make(map[string]int64)
	byClient := make(map[string]int64)
	clientIPs := make(map[string]map[string]struct{})
	for k, ep := range d.episodes {
		if nowSec-ep.EndSec > d.cfg.ActiveWindowSec {
			continue
		}
		byInbound[k.Inbound]++
		if k.User != "" {
			if _, ok := clientIPs[k.User]; !ok {
				clientIPs[k.User] = make(map[string]struct{})
			}
			clientIPs[k.User][k.NormalizedIP] = struct{}{}
		}
	}
	for u, ips := range clientIPs {
		byClient[u] = int64(len(ips))
	}
	return byInbound, byClient
}

// Evaluate ingests peer activity snapshots at timestamp nowSec, updates sliding
// active episodes, prunes expired entries, and returns per-(inbound, user)
// confirmed concurrent device counts.
func (d *DeviceDetector) Evaluate(peers []core.PeerActivity, nowSec int64) []PairObservation {
	d.mu.Lock()
	defer d.mu.Unlock()

	for _, p := range peers {
		if p.Inbound == "" || p.NormalizedIP == "" {
			continue
		}
		ts := p.LastActiveSec
		if ts <= 0 {
			ts = nowSec
		}
		k := episodeKey{
			Inbound:      p.Inbound,
			User:         p.User,
			NormalizedIP: p.NormalizedIP,
		}
		ep, exists := d.episodes[k]
		if !exists {
			d.episodes[k] = &ipEpisode{
				RawIP:    p.RawIP,
				StartSec: ts,
				EndSec:   ts,
			}
			continue
		}
		if ts-ep.EndSec > d.cfg.EpisodeGapSec {
			// Previous burst went quiet beyond gap threshold; start a new episode so
			// returning to an earlier IP after a long cellular trip does not look concurrent.
			ep.StartSec = ts
			ep.EndSec = ts
		} else {
			if ts > ep.EndSec {
				ep.EndSec = ts
			}
			if ts < ep.StartSec {
				ep.StartSec = ts
			}
		}
		if p.RawIP != "" {
			ep.RawIP = p.RawIP
		}
	}

	type groupedEp struct {
		norm string
		ep   *ipEpisode
	}
	grouped := make(map[pairKey][]groupedEp)
	for k, ep := range d.episodes {
		if nowSec-ep.EndSec > d.cfg.ActiveWindowSec {
			delete(d.episodes, k)
			continue
		}
		pk := pairKey{Inbound: k.Inbound, User: k.User}
		grouped[pk] = append(grouped[pk], groupedEp{norm: k.NormalizedIP, ep: ep})
	}

	results := make([]PairObservation, 0, len(grouped))
	for pk, list := range grouped {
		// Sort active IPs by most recently active descending
		for i := 1; i < len(list); i++ {
			cur := list[i]
			j := i - 1
			for j >= 0 && list[j].ep.EndSec < cur.ep.EndSec {
				list[j+1] = list[j]
				j--
			}
			list[j+1] = cur
		}

		activeIPs := make([]ObservedIP, 0, len(list))
		intervals := make([]ipEpisode, 0, len(list))
		for _, item := range list {
			activeIPs = append(activeIPs, ObservedIP{
				Norm:          item.norm,
				Raw:           item.ep.RawIP,
				LastActiveSec: item.ep.EndSec,
			})
			intervals = append(intervals, *item.ep)
		}

		confirmed := maxSustainedOverlap(intervals, d.cfg.OverlapConfirmSec)
		if confirmed < 1 && len(activeIPs) > 0 {
			confirmed = 1
		}

		results = append(results, PairObservation{
			Inbound:        pk.Inbound,
			User:           pk.User,
			ConfirmedCount: confirmed,
			ActiveIPs:      activeIPs,
		})
	}
	return results
}

// maxSustainedOverlap returns the maximum K intervals whose intersection length
// is >= confirmSec. Because intervals [s, e] intersect by >= D iff there exists
// t inside all shrunken intervals [s, e-D], sweep-line over [s, e-D] gives exact K.
func maxSustainedOverlap(intervals []ipEpisode, confirmSec int64) int {
	if len(intervals) == 0 {
		return 0
	}
	if confirmSec <= 0 {
		return len(intervals)
	}
	type point struct {
		ts    int64
		delta int // +1 start before -1 end so closed endpoints [s, e-D] overlap cleanly
	}
	points := make([]point, 0, len(intervals)*2)
	for _, iv := range intervals {
		if iv.EndSec-iv.StartSec < confirmSec {
			continue
		}
		points = append(points,
			point{ts: iv.StartSec, delta: 1},
			point{ts: iv.EndSec - confirmSec, delta: -1},
		)
	}
	if len(points) == 0 {
		return 1
	}
	// Sort by ts ascending; on tie put +1 before -1 so zero-width [t, t] (exact confirmSec overlap) counts.
	for i := 1; i < len(points); i++ {
		cur := points[i]
		j := i - 1
		for j >= 0 && (points[j].ts > cur.ts || (points[j].ts == cur.ts && points[j].delta < cur.delta)) {
			points[j+1] = points[j]
			j--
		}
		points[j+1] = cur
	}
	maxDepth := 1
	curDepth := 0
	for _, pt := range points {
		curDepth += pt.delta
		if curDepth > maxDepth {
			maxDepth = curDepth
		}
	}
	return maxDepth
}

// Global detector & monitor state
var (
	defaultDetector = NewDeviceDetector(DefaultDeviceDetectorConfig())

	monitorMu     sync.Mutex
	monitorStopCh chan struct{}
	monitorCore   *core.Core

	deviceWriteMu sync.Mutex
)

func StartDeviceMonitor(c *core.Core) {
	monitorMu.Lock()
	defer monitorMu.Unlock()
	if monitorStopCh != nil {
		return
	}
	monitorCore = c
	stopCh := make(chan struct{})
	monitorStopCh = stopCh
	go runDeviceMonitor(c, stopCh)
}

func StopDeviceMonitor() {
	monitorMu.Lock()
	ch := monitorStopCh
	monitorStopCh = nil
	monitorMu.Unlock()
	if ch != nil {
		close(ch)
	}
}

func runDeviceMonitor(c *core.Core, stopCh <-chan struct{}) {
	ticker := time.NewTicker(DefaultMonitorSweepSec)
	defer ticker.Stop()

	var notifyCh <-chan struct{}
	if c != nil && c.ConnTracker() != nil {
		notifyCh = c.ConnTracker().NotifyChan()
	}

	svc := &DeviceService{}
	for {
		select {
		case <-stopCh:
			return
		case <-notifyCh:
			svc.SweepTracker(c)
		case <-ticker.C:
			if c != nil && c.ConnTracker() != nil && notifyCh == nil {
				notifyCh = c.ConnTracker().NotifyChan()
			}
			svc.SweepTracker(c)
			if err := svc.EnforceKnownLimits(database.GetDB()); err != nil {
				logger.Warning("recheck device limits:", err)
			}
		}
	}
}

type DeviceService struct{}

func (s *DeviceService) Detector() *DeviceDetector {
	return defaultDetector
}

func (s *DeviceService) SweepTracker(c *core.Core) {
	if c == nil || c.ConnTracker() == nil {
		return
	}
	db := database.GetDB()
	if db == nil {
		return
	}
	now := time.Now().Unix()
	peers := c.ConnTracker().SnapshotActivePeers(defaultDetector.cfg.ActiveWindowSec, now)
	observations := defaultDetector.Evaluate(peers, now)
	for _, obs := range observations {
		enforceId, _, err := s.RecordConcurrentObservation(db, obs.Inbound, obs.User, obs.ConfirmedCount, obs.ActiveIPs, now)
		if err != nil {
			logger.Warning("RecordConcurrentObservation failed:", err)
			continue
		}
		if enforceId > 0 {
			if err := s.EnforceInboundOverLimit(db, enforceId); err != nil {
				logger.Warning("EnforceInboundOverLimit failed:", err)
			}
		}
	}
}

type SubDeviceInput struct {
	Client    *model.Client
	Inbounds  []model.Inbound
	Sid       string
	Hwid      string
	UserAgent string
	RemoteIP  string
	NowSec    int64
}

func NormalizeUserAgentFamily(ua string) string {
	l := strings.ToLower(strings.TrimSpace(ua))
	if l == "" {
		return "Unknown"
	}
	switch {
	case strings.Contains(l, "nekobox") || strings.Contains(l, "nb4a"):
		return "NekoBox"
	case strings.Contains(l, "nekoray"):
		return "NekoRay"
	case strings.Contains(l, "v2rayng"):
		return "v2rayNG"
	case strings.Contains(l, "v2rayn"):
		return "v2rayN"
	case strings.Contains(l, "shadowrocket"):
		return "Shadowrocket"
	case strings.Contains(l, "quantumult"):
		return "QuantumultX"
	case strings.Contains(l, "surge"):
		return "Surge"
	case strings.Contains(l, "loon"):
		return "Loon"
	case strings.Contains(l, "stash"):
		return "Stash"
	case strings.Contains(l, "flclash"):
		return "FlClash"
	case strings.Contains(l, "clash-verge") || strings.Contains(l, "clash verge"):
		return "ClashVerge"
	case strings.Contains(l, "clashx"):
		return "ClashX"
	case strings.Contains(l, "clash") || strings.Contains(l, "mihomo"):
		return "Clash"
	case strings.Contains(l, "hiddify"):
		return "Hiddify"
	case strings.Contains(l, "karing"):
		return "Karing"
	case strings.Contains(l, "happ"):
		return "Happ"
	case strings.Contains(l, "streisand"):
		return "Streisand"
	case strings.Contains(l, "sing-box") || strings.Contains(l, "sfa/") || strings.Contains(l, "sfi/") || strings.Contains(l, "sfm/") || strings.Contains(l, "sft/"):
		return "sing-box"
	case strings.Contains(l, "passwall") || strings.Contains(l, "openclash"):
		return "Router"
	case strings.Contains(l, "curl"):
		return "curl"
	case strings.Contains(l, "wget"):
		return "wget"
	case strings.Contains(l, "android"):
		return "Browser-Android"
	case strings.Contains(l, "iphone") || strings.Contains(l, "ipad") || strings.Contains(l, "ios"):
		return "Browser-iOS"
	case strings.Contains(l, "mozilla") || strings.Contains(l, "chrome") || strings.Contains(l, "safari") || strings.Contains(l, "edge"):
		return "Browser-Desktop"
	default:
		// Strip trailing version part after '/'
		if idx := strings.IndexByte(ua, '/'); idx > 0 {
			return truncateStr(strings.TrimSpace(ua[:idx]), 48)
		}
		return truncateStr(strings.TrimSpace(ua), 48)
	}
}

func truncateStr(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen]
}

func BuildSubDeviceKey(sid string, hwid string, uaFamily string) string {
	cleanHwid := truncateStr(strings.TrimSpace(hwid), 128)
	if cleanHwid != "" {
		return "hwid:" + cleanHwid
	}
	cleanSid := truncateStr(strings.TrimSpace(sid), 64)
	if cleanSid != "" {
		return "sid:" + cleanSid + "|ua:" + uaFamily
	}
	return "nosid|ua:" + uaFamily
}

func bumpLastUpdate(now int64) {
	if now <= 0 {
		now = time.Now().Unix()
	}
	if now <= LastUpdate {
		LastUpdate++
	} else {
		LastUpdate = now
	}
}

// RecordSubAccess records or refreshes a subscription client device for each target inbound.
// Returns the list of inbound IDs that exceeded their max_devices threshold.
func (s *DeviceService) RecordSubAccess(db *gorm.DB, in SubDeviceInput) ([]uint, error) {
	if db == nil || in.Client == nil || len(in.Inbounds) == 0 {
		return nil, nil
	}
	deviceWriteMu.Lock()
	defer deviceWriteMu.Unlock()
	now := in.NowSec
	if now <= 0 {
		now = time.Now().Unix()
	}
	normIP, rawIP := core.NormalizeIPString(in.RemoteIP)
	uaFamily := NormalizeUserAgentFamily(in.UserAgent)
	rawUA := truncateStr(strings.TrimSpace(in.UserAgent), 256)
	sid := truncateStr(strings.TrimSpace(in.Sid), 64)
	hwid := truncateStr(strings.TrimSpace(in.Hwid), 128)
	deviceKey := BuildSubDeviceKey(sid, hwid, uaFamily)

	var exceedIds []uint
	var createdNew bool

	err := db.Transaction(func(tx *gorm.DB) error {
		for _, inb := range in.Inbounds {
			err := tx.Select("id", "tag", "invalidated", "max_devices").Where("id = ?", inb.Id).First(&inb).Error
			if err == gorm.ErrRecordNotFound {
				continue
			}
			if err != nil {
				return err
			}
			if inb.Invalidated {
				continue
			}
			var existing model.DeviceRecord
			findErr := tx.Where("inbound_id = ? AND device_key = ?", inb.Id, deviceKey).First(&existing).Error
			if findErr == nil {
				updates := map[string]interface{}{
					"last_active_at": now,
					"ua_family":      uaFamily,
				}
				if rawUA != "" {
					updates["raw_ua"] = rawUA
				}
				if normIP != "" {
					updates["ip"] = normIP
				}
				if rawIP != "" {
					updates["raw_ip"] = rawIP
				}
				if sid != "" && existing.Sid == "" {
					updates["sid"] = sid
				}
				if hwid != "" && existing.Hwid == "" {
					updates["hwid"] = hwid
				}
				if err := tx.Model(&existing).Updates(updates).Error; err != nil {
					return err
				}
				continue
			}
			if findErr != gorm.ErrRecordNotFound {
				return findErr
			}

			rec := model.DeviceRecord{
				InboundId:    inb.Id,
				InboundTag:   inb.Tag,
				ClientId:     in.Client.Id,
				ClientName:   in.Client.Name,
				DeviceKey:    deviceKey,
				Source:       "sub",
				Sid:          sid,
				Hwid:         hwid,
				UaFamily:     uaFamily,
				RawUa:        rawUA,
				Ip:           normIP,
				RawIp:        rawIP,
				ConnBound:    false,
				FirstSeenAt:  now,
				LastActiveAt: now,
			}
			if err := tx.Create(&rec).Error; err != nil {
				return err
			}
			createdNew = true

			if inb.MaxDevices > 0 {
				var count int64
				if err := tx.Model(&model.DeviceRecord{}).Where("inbound_id = ?", inb.Id).Count(&count).Error; err != nil {
					return err
				}
				if count > int64(inb.MaxDevices) {
					exceedIds = append(exceedIds, inb.Id)
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if createdNew {
		bumpLastUpdate(now)
	}
	return exceedIds, nil
}

func baselineConnKey(inboundTag string, clientName string) string {
	if clientName != "" {
		return "conn:" + clientName + ":1"
	}
	return "conn:inbound:" + inboundTag + ":1"
}

// RecordConcurrentObservation aligns connection-layer observations with existing
// device records and monotonically raises the recorded device count when confirmed
// concurrent devices exceed previously recorded devices for (inbound, user).
func (s *DeviceService) RecordConcurrentObservation(db *gorm.DB, inboundTag string, clientName string, confirmedCount int, activeIPs []ObservedIP, nowSec int64) (uint, bool, error) {
	if db == nil || inboundTag == "" || len(activeIPs) == 0 {
		return 0, false, nil
	}
	deviceWriteMu.Lock()
	defer deviceWriteMu.Unlock()
	if nowSec <= 0 {
		nowSec = time.Now().Unix()
	}
	if confirmedCount < 1 {
		confirmedCount = 1
	}

	var enforceInboundId uint
	var changed bool

	err := db.Transaction(func(tx *gorm.DB) error {
		var inb model.Inbound
		if err := tx.Where("tag = ?", inboundTag).First(&inb).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return nil
			}
			return err
		}
		if inb.Invalidated {
			return nil
		}

		var clientId uint
		if clientName != "" {
			var cl model.Client
			if err := tx.Select("id").Where("name = ?", clientName).First(&cl).Error; err == nil {
				clientId = cl.Id
			}
		}

		var existing []model.DeviceRecord
		if err := tx.Where("inbound_id = ? AND client_name = ?", inb.Id, clientName).Order("id asc").Find(&existing).Error; err != nil {
			return err
		}

		usedKeySet := make(map[string]struct{}, len(existing))
		usedIPSet := make(map[string]struct{}, len(existing))
		for _, rec := range existing {
			usedKeySet[rec.DeviceKey] = struct{}{}
			if rec.ConnBound && rec.Ip != "" {
				usedIPSet[rec.Ip] = struct{}{}
			}
		}

		if len(existing) == 0 {
			for i := 0; i < confirmedCount; i++ {
				ip := activeIPs[i%len(activeIPs)]
				src := "conn"
				key := baselineConnKey(inboundTag, clientName)
				if i > 0 {
					src = "concurrent"
					key = nextConcurrentKey(inb.Id, clientName, usedKeySet)
				}
				usedKeySet[key] = struct{}{}
				rec := model.DeviceRecord{
					InboundId:    inb.Id,
					InboundTag:   inb.Tag,
					ClientId:     clientId,
					ClientName:   clientName,
					DeviceKey:    key,
					Source:       src,
					Ip:           ip.Norm,
					RawIp:        ip.Raw,
					ConnBound:    true,
					FirstSeenAt:  nowSec,
					LastActiveAt: nowSec,
				}
				if err := tx.Create(&rec).Error; err != nil {
					return err
				}
			}
			changed = true
		} else {
			// 1. Bind unactivated sub-scan records only up to confirmed concurrent demand
			//    (or bind the first record if none are bound yet), so scan + first connect stays 1 device
			//    and a single phone switching Wi-Fi -> 5G does not consume a second device's scan slot.
			boundCount := 0
			for _, rec := range existing {
				if rec.ConnBound {
					boundCount++
				}
			}
			neededBindings := 0
			if boundCount == 0 {
				neededBindings = 1
			}
			if confirmedCount > boundCount && confirmedCount-boundCount > neededBindings {
				neededBindings = confirmedCount - boundCount
			}

			for i := range existing {
				if neededBindings <= 0 {
					break
				}
				if !existing[i].ConnBound {
					var assigned ObservedIP
					foundUnused := false
					for _, candidate := range activeIPs {
						if _, used := usedIPSet[candidate.Norm]; !used {
							assigned = candidate
							foundUnused = true
							break
						}
					}
					if !foundUnused {
						assigned = activeIPs[0]
					}
					usedIPSet[assigned.Norm] = struct{}{}
					updates := map[string]interface{}{
						"conn_bound":     true,
						"ip":             assigned.Norm,
						"raw_ip":         assigned.Raw,
						"last_active_at": nowSec,
					}
					if clientId > 0 && existing[i].ClientId == 0 {
						updates["client_id"] = clientId
					}
					if err := tx.Model(&existing[i]).Updates(updates).Error; err != nil {
						return err
					}
					existing[i].ConnBound = true
					existing[i].Ip = assigned.Norm
					existing[i].LastActiveAt = nowSec
					neededBindings--
					changed = true
				}
			}

			// 2. Refresh active timestamp / latest IP for already-bound devices (throttled writes).
			activeByNorm := make(map[string]ObservedIP, len(activeIPs))
			for _, ip := range activeIPs {
				activeByNorm[ip.Norm] = ip
			}
			for i := range existing {
				if !existing[i].ConnBound {
					continue
				}
				matched, ok := activeByNorm[existing[i].Ip]
				if !ok && len(existing) == 1 && confirmedCount == 1 {
					// Single device switched IP non-concurrently; track latest IP without adding a record.
					matched = activeIPs[0]
					ok = true
				}
				if ok && (existing[i].Ip != matched.Norm || nowSec-existing[i].LastActiveAt >= DefaultHeartbeatWriteSec) {
					updates := map[string]interface{}{
						"last_active_at": nowSec,
						"ip":             matched.Norm,
						"raw_ip":         matched.Raw,
					}
					if err := tx.Model(&existing[i]).Updates(updates).Error; err != nil {
						return err
					}
				}
			}

			// 3. Monotonically grow if confirmed simultaneous devices exceed recorded devices.
			if confirmedCount > len(existing) {
				deficit := confirmedCount - len(existing)
				for d := 0; d < deficit; d++ {
					var assigned ObservedIP
					foundUnused := false
					for _, candidate := range activeIPs {
						if _, used := usedIPSet[candidate.Norm]; !used {
							assigned = candidate
							foundUnused = true
							break
						}
					}
					if !foundUnused {
						assigned = activeIPs[(len(existing)+d)%len(activeIPs)]
					}
					usedIPSet[assigned.Norm] = struct{}{}
					key := nextConcurrentKey(inb.Id, clientName, usedKeySet)
					usedKeySet[key] = struct{}{}
					rec := model.DeviceRecord{
						InboundId:    inb.Id,
						InboundTag:   inb.Tag,
						ClientId:     clientId,
						ClientName:   clientName,
						DeviceKey:    key,
						Source:       "concurrent",
						Ip:           assigned.Norm,
						RawIp:        assigned.Raw,
						ConnBound:    true,
						FirstSeenAt:  nowSec,
						LastActiveAt: nowSec,
					}
					if err := tx.Create(&rec).Error; err != nil {
						return err
					}
				}
				changed = true
			}
		}

		if inb.MaxDevices > 0 {
			var totalCount int64
			if err := tx.Model(&model.DeviceRecord{}).Where("inbound_id = ?", inb.Id).Count(&totalCount).Error; err != nil {
				return err
			}
			if totalCount > int64(inb.MaxDevices) {
				enforceInboundId = inb.Id
			}
		}
		return nil
	})
	if err != nil {
		return 0, false, err
	}
	if changed {
		bumpLastUpdate(nowSec)
	}
	return enforceInboundId, changed, nil
}

func nextConcurrentKey(inboundId uint, clientName string, used map[string]struct{}) string {
	for slot := 2; ; slot++ {
		key := fmt.Sprintf("conc:%d:%s:#%d", inboundId, clientName, slot)
		if _, exists := used[key]; !exists {
			return key
		}
	}
}

// EnforceInboundOverLimit checks whether inboundId exceeds its MaxDevices and
// executes either "invalidate" (mark invalidated, kick connections, hot-remove) or
// "delete" (audit snapshot, remove client links, kick connections, hot-remove, delete DB row).
func (s *DeviceService) EnforceInboundOverLimit(db *gorm.DB, inboundId uint) error {
	if db == nil || inboundId == 0 {
		return nil
	}

	deviceWriteMu.Lock()
	defer deviceWriteMu.Unlock()

	var targetTag string
	var actionTaken string
	now := time.Now().Unix()

	err := db.Transaction(func(tx *gorm.DB) error {
		var inb model.Inbound
		if err := tx.Where("id = ?", inboundId).First(&inb).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return nil
			}
			return err
		}
		if inb.MaxDevices <= 0 || inb.Invalidated {
			return nil
		}

		var records []model.DeviceRecord
		if err := tx.Where("inbound_id = ?", inb.Id).Order("id asc").Find(&records).Error; err != nil {
			return err
		}
		if len(records) <= inb.MaxDevices {
			return nil
		}

		detailsBytes, _ := json.Marshal(records)
		reason := fmt.Sprintf("device_limit_exceeded:%d/%d", len(records), inb.MaxDevices)
		targetTag = inb.Tag

		if inb.OverLimitAction == "delete" {
			actionTaken = "delete"
			cs := &ClientService{}
			if err := cs.UpdateClientsOnInboundDelete(tx, inb.Id, inb.Tag); err != nil {
				return err
			}
			if err := tx.Where("inbound_id = ?", inb.Id).Delete(&model.DeviceRecord{}).Error; err != nil {
				return err
			}
			if err := tx.Where("id = ?", inb.Id).Delete(&model.Inbound{}).Error; err != nil {
				return err
			}
			if err := tx.Create(&model.DeviceLimitLog{
				InboundId:   inb.Id,
				InboundTag:  inb.Tag,
				InboundType: inb.Type,
				Action:      "delete",
				DeviceCount: len(records),
				MaxDevices:  inb.MaxDevices,
				Reason:      reason,
				Details:     string(detailsBytes),
				CreatedAt:   now,
			}).Error; err != nil {
				return err
			}
			if err := tx.Create(&model.Changes{
				DateTime: now,
				Actor:    "DeviceLimit",
				Key:      "inbounds",
				Action:   "del",
				Obj:      json.RawMessage(fmt.Sprintf("%q", inb.Tag)),
			}).Error; err != nil {
				return err
			}
		} else {
			actionTaken = "invalidate"
			if err := tx.Model(&model.Inbound{}).Where("id = ?", inb.Id).Updates(map[string]interface{}{
				"invalidated":        true,
				"invalidated_at":     now,
				"invalidated_reason": reason,
			}).Error; err != nil {
				return err
			}
			if err := tx.Create(&model.DeviceLimitLog{
				InboundId:   inb.Id,
				InboundTag:  inb.Tag,
				InboundType: inb.Type,
				Action:      "invalidate",
				DeviceCount: len(records),
				MaxDevices:  inb.MaxDevices,
				Reason:      reason,
				Details:     string(detailsBytes),
				CreatedAt:   now,
			}).Error; err != nil {
				return err
			}
			if err := tx.Create(&model.Changes{
				DateTime: now,
				Actor:    "DeviceLimit",
				Key:      "inbounds",
				Action:   "disable",
				Obj:      json.RawMessage(fmt.Sprintf("%q", inb.Tag)),
			}).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	if actionTaken == "" || targetTag == "" {
		return nil
	}

	logger.Warningf("Inbound [%s] over device limit -> action=%s", targetTag, actionTaken)
	defaultDetector.ClearInbound(targetTag)
	if corePtr != nil {
		if tracker := corePtr.ConnTracker(); tracker != nil {
			tracker.BlockInbound(targetTag)
		}
		if corePtr.IsRunning() {
			if err := corePtr.RemoveInbound(targetTag); err != nil {
				logger.Warning("remove invalidated inbound:", err)
			}
		}
	}
	bumpLastUpdate(now)
	return nil
}

func (s *DeviceService) EnforceKnownLimits(db *gorm.DB) error {
	if db == nil {
		return nil
	}
	var inboundIDs []uint
	if err := db.Table("inbounds").Joins("JOIN device_records ON device_records.inbound_id = inbounds.id").
		Where("inbounds.max_devices > 0 AND inbounds.invalidated = false").
		Group("inbounds.id").Having("count(*) > inbounds.max_devices").Pluck("inbounds.id", &inboundIDs).Error; err != nil {
		return err
	}
	for _, id := range inboundIDs {
		if err := s.EnforceInboundOverLimit(db, id); err != nil {
			return err
		}
	}
	return nil
}

type DeviceRecordView struct {
	model.DeviceRecord
	Online bool `json:"online"`
}

func (s *DeviceService) GetDeviceRecords(inboundId uint, clientName string) (map[string]interface{}, error) {
	db := database.GetDB()
	now := time.Now().Unix()

	query := db.Model(&model.DeviceRecord{})
	if inboundId > 0 {
		query = query.Where("inbound_id = ?", inboundId)
	}
	if clientName != "" {
		query = query.Where("client_name = ?", clientName)
	}

	var records []model.DeviceRecord
	if err := query.Order("id asc").Find(&records).Error; err != nil {
		return nil, err
	}

	views := make([]DeviceRecordView, 0, len(records))
	for _, rec := range records {
		online := false
		if rec.ConnBound && rec.Ip != "" {
			online = defaultDetector.IsPeerOnline(rec.InboundTag, rec.ClientName, rec.Ip, now)
		}
		views = append(views, DeviceRecordView{
			DeviceRecord: rec,
			Online:       online,
		})
	}

	res := map[string]interface{}{
		"devices": views,
	}

	if inboundId > 0 {
		var inb model.Inbound
		if err := db.Where("id = ?", inboundId).First(&inb).Error; err == nil {
			res["inbound"] = map[string]interface{}{
				"id":                 inb.Id,
				"tag":                inb.Tag,
				"type":               inb.Type,
				"max_devices":        inb.MaxDevices,
				"over_limit_action":  inb.OverLimitAction,
				"invalidated":        inb.Invalidated,
				"invalidated_at":     inb.InvalidatedAt,
				"invalidated_reason": inb.InvalidatedReason,
				"device_count":       len(views),
			}
		}
	}

	if clientName != "" {
		distinctKeys := make(map[string]struct{})
		for _, v := range views {
			distinctKeys[v.DeviceKey] = struct{}{}
		}
		res["client"] = map[string]interface{}{
			"name":         clientName,
			"device_count": len(distinctKeys),
		}
	}

	return res, nil
}

func (s *DeviceService) DeleteDeviceRecord(db *gorm.DB, id uint) error {
	if db == nil {
		db = database.GetDB()
	}
	var rec model.DeviceRecord
	if err := db.Where("id = ?", id).First(&rec).Error; err != nil {
		return err
	}
	if err := db.Where("id = ?", id).Delete(&model.DeviceRecord{}).Error; err != nil {
		return err
	}
	defaultDetector.ClearPair(rec.InboundTag, rec.ClientName)
	if corePtr != nil && corePtr.ConnTracker() != nil {
		corePtr.ConnTracker().ClearPeerHistory(rec.InboundTag, rec.ClientName)
	}
	bumpLastUpdate(time.Now().Unix())
	return nil
}

func (s *DeviceService) ResetDevices(db *gorm.DB, inboundId uint, clientName string) error {
	if db == nil {
		db = database.GetDB()
	}
	if inboundId == 0 && clientName == "" {
		return fmt.Errorf("inbound_id or client_name required")
	}
	var inboundTag string
	if inboundId > 0 {
		var inb model.Inbound
		if err := db.Select("tag").Where("id = ?", inboundId).First(&inb).Error; err == nil {
			inboundTag = inb.Tag
		}
		if err := db.Where("inbound_id = ?", inboundId).Delete(&model.DeviceRecord{}).Error; err != nil {
			return err
		}
		defaultDetector.ClearInbound(inboundTag)
		if corePtr != nil && corePtr.ConnTracker() != nil && inboundTag != "" {
			corePtr.ConnTracker().ClearPeerHistory(inboundTag, "")
		}
	} else {
		if err := db.Where("client_name = ?", clientName).Delete(&model.DeviceRecord{}).Error; err != nil {
			return err
		}
		defaultDetector.ClearClient(clientName)
		if corePtr != nil && corePtr.ConnTracker() != nil {
			corePtr.ConnTracker().ClearPeerHistory("", clientName)
		}
	}
	bumpLastUpdate(time.Now().Unix())
	return nil
}

// RestoreInbound clears all recorded devices for the inbound, lifts invalidation,
// logs a restore event, and hot-starts the inbound in sing-box if running.
func (s *DeviceService) RestoreInbound(db *gorm.DB, inboundId uint, actor string) error {
	if db == nil {
		db = database.GetDB()
	}
	if actor == "" {
		actor = "admin"
	}
	deviceWriteMu.Lock()
	defer deviceWriteMu.Unlock()
	now := time.Now().Unix()
	var inb model.Inbound

	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id = ?", inboundId).First(&inb).Error; err != nil {
			return err
		}
		var prevCount int64
		tx.Model(&model.DeviceRecord{}).Where("inbound_id = ?", inb.Id).Count(&prevCount)

		if err := tx.Where("inbound_id = ?", inb.Id).Delete(&model.DeviceRecord{}).Error; err != nil {
			return err
		}
		if err := tx.Model(&model.Inbound{}).Where("id = ?", inb.Id).Updates(map[string]interface{}{
			"invalidated":        false,
			"invalidated_at":     0,
			"invalidated_reason": "",
		}).Error; err != nil {
			return err
		}
		if err := tx.Create(&model.DeviceLimitLog{
			InboundId:   inb.Id,
			InboundTag:  inb.Tag,
			InboundType: inb.Type,
			Action:      "restore",
			DeviceCount: int(prevCount),
			MaxDevices:  inb.MaxDevices,
			Reason:      "manual_restore_and_reset",
			Details:     "[]",
			CreatedAt:   now,
		}).Error; err != nil {
			return err
		}
		return tx.Create(&model.Changes{
			DateTime: now,
			Actor:    actor,
			Key:      "inbounds",
			Action:   "restore",
			Obj:      json.RawMessage(fmt.Sprintf("%q", inb.Tag)),
		}).Error
	})
	if err != nil {
		return err
	}

	defaultDetector.ClearInbound(inb.Tag)
	if corePtr != nil && corePtr.ConnTracker() != nil {
		corePtr.ConnTracker().ClearPeerHistory(inb.Tag, "")
		if !corePtr.IsRunning() {
			corePtr.ConnTracker().AllowInbound(inb.Tag)
		}
	}
	if corePtr != nil && corePtr.IsRunning() {
		is := &InboundService{}
		if err := is.RestartInbounds(db, []uint{inb.Id}); err != nil {
			return err
		}
	}
	bumpLastUpdate(now)
	return nil
}

func (s *DeviceService) GetLimitLogs(db *gorm.DB, limit int) ([]model.DeviceLimitLog, error) {
	if db == nil {
		db = database.GetDB()
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var logs []model.DeviceLimitLog
	err := db.Model(&model.DeviceLimitLog{}).Order("id desc").Limit(limit).Find(&logs).Error
	return logs, err
}

func (s *DeviceService) ClearLimitLogs(db *gorm.DB) error {
	if db == nil {
		db = database.GetDB()
	}
	return db.Where("1 = 1").Delete(&model.DeviceLimitLog{}).Error
}

func (s *DeviceService) GetInboundDeviceCounts(db *gorm.DB) (map[uint]int64, error) {
	counts := make(map[uint]int64)
	type row struct {
		InboundId uint
		Cnt       int64
	}
	var rows []row
	err := db.Model(&model.DeviceRecord{}).
		Select("inbound_id, COUNT(*) as cnt").
		Group("inbound_id").
		Scan(&rows).Error
	if err != nil {
		return counts, err
	}
	for _, r := range rows {
		counts[r.InboundId] = r.Cnt
	}
	return counts, nil
}

func (s *DeviceService) GetClientDeviceCounts(db *gorm.DB) (map[string]int64, error) {
	counts := make(map[string]int64)
	type row struct {
		ClientName string
		Cnt        int64
	}
	var rows []row
	err := db.Model(&model.DeviceRecord{}).
		Select("client_name, COUNT(DISTINCT device_key) as cnt").
		Where("client_name <> ''").
		Group("client_name").
		Scan(&rows).Error
	if err != nil {
		return counts, err
	}
	for _, r := range rows {
		counts[r.ClientName] = r.Cnt
	}
	return counts, nil
}
