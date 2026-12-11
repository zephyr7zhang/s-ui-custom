package core

import (
	"math"
	"sync"
	"time"

	"github.com/alireza0/s-ui/database/model"
	"github.com/alireza0/s-ui/logger"
)

type DailyUsage struct {
	ClientID uint
	Day      int
	Bytes    int64
}

type dailyUser struct {
	limit int64
	usage DailyUsage
	saved DailyUsage
}

type dailyQuotas struct {
	mu       sync.Mutex
	flush    sync.Mutex
	users    map[string]*dailyUser
	byID     map[uint]*dailyUser
	location *time.Location
	now      func() time.Time
	persist  func([]DailyUsage) error
}

func DailyQuotaDay(now time.Time, loc *time.Location) int {
	year, month, day := now.In(loc).Date()
	return year*10000 + int(month)*100 + day
}

func (c *ConnTracker) ConfigureDailyQuotas(clients []model.Client, loc *time.Location, persist func([]DailyUsage) error) {
	q := &c.daily
	q.mu.Lock()
	q.location, q.persist = loc, persist
	users := make(map[string]*dailyUser, len(clients))
	byID := make(map[uint]*dailyUser, len(clients))
	var blocked []string
	day := DailyQuotaDay(q.now(), loc)
	for _, client := range clients {
		state, ok := q.byID[client.Id]
		stored := DailyUsage{ClientID: client.Id, Day: client.DailyDay, Bytes: client.DailyUsed}
		if !ok {
			state = &dailyUser{usage: stored, saved: stored}
		}
		state.limit = client.DailyLimit
		users[client.Name] = state
		byID[client.Id] = state
		if state.limit > 0 && state.usage.Day == day && state.usage.Bytes >= state.limit {
			blocked = append(blocked, client.Name)
		}
	}
	q.users, q.byID = users, byID
	q.mu.Unlock()

	for _, name := range blocked {
		c.closeOverQuotaUser(name)
	}
}

func (q *dailyQuotas) blocked(name string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	state := q.users[name]
	return state != nil && state.limit > 0 && state.usage.Bytes >= state.limit &&
		state.usage.Day == DailyQuotaDay(q.now(), q.location)
}

func (q *dailyQuotas) add(name string, bytes int64) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	state := q.users[name]
	if state == nil || bytes <= 0 {
		return false
	}
	day := DailyQuotaDay(q.now(), q.location)
	if state.usage.Day != day {
		state.usage.Day = day
		state.usage.Bytes = 0
	}
	wasBlocked := state.limit > 0 && state.usage.Bytes >= state.limit
	state.usage.Bytes += min(bytes, math.MaxInt64-state.usage.Bytes)
	return !wasBlocked && state.limit > 0 && state.usage.Bytes >= state.limit
}

func (c *ConnTracker) countDailyTraffic(name string, bytes int64) {
	if c.daily.add(name, bytes) {
		c.closeOverQuotaUser(name)
		if err := c.SaveDailyUsage(); err != nil {
			logger.Warning("save exhausted daily quota:", err)
		}
	}
}

func (c *ConnTracker) DailyUsage(name string) (int64, bool) {
	q := &c.daily
	q.mu.Lock()
	defer q.mu.Unlock()
	state := q.users[name]
	if state == nil {
		return 0, false
	}
	if state.usage.Day != DailyQuotaDay(q.now(), q.location) {
		return 0, true
	}
	return state.usage.Bytes, true
}

func (c *ConnTracker) SaveDailyUsage() error {
	q := &c.daily
	q.flush.Lock()
	defer q.flush.Unlock()
	q.mu.Lock()
	persist := q.persist
	var changed []DailyUsage
	for _, state := range q.byID {
		if state.usage != state.saved {
			changed = append(changed, state.usage)
		}
	}
	q.mu.Unlock()
	if persist == nil || len(changed) == 0 {
		return nil
	}
	if err := persist(changed); err != nil {
		return err
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	for _, usage := range changed {
		if state := q.byID[usage.ClientID]; state != nil && state.usage == usage {
			state.saved = usage
		}
	}
	return nil
}
