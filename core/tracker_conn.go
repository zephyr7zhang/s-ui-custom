package core

import (
	"context"
	"net"
	"net/netip"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gofrs/uuid/v5"
	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing/common/buf"
	"github.com/sagernet/sing/common/bufio"
	M "github.com/sagernet/sing/common/metadata"
	"github.com/sagernet/sing/common/network"
)

type ConnectionInfo struct {
	ID         string
	Conn       net.Conn
	PacketConn network.PacketConn
	Inbound    string
	User       string
	SourceIP   string // Normalized IP (IPv4 single IP, IPv6 /64 prefix)
	RawIP      string // Unmapped raw IP
	Type       string // "tcp" or "udp"
	LastActive *atomic.Int64
}

type peerKey struct {
	Inbound      string
	User         string
	NormalizedIP string
}

type peerActivity struct {
	RawIP         string
	LastActiveSec int64
}

type PeerActivity struct {
	Inbound       string
	User          string
	NormalizedIP  string
	RawIP         string
	LastActiveSec int64
	ActiveConns   int
}

type ConnTracker struct {
	access          sync.Mutex
	connections     map[string]*ConnectionInfo
	recentPeers     map[peerKey]*peerActivity
	blockedInbounds map[string]bool
	daily           dailyQuotas
	coarseNowSec    atomic.Int64
	notifyCh        chan struct{}
	done            chan struct{}
	closeOnce       sync.Once
}

func NewConnTracker() *ConnTracker {
	ct := &ConnTracker{
		connections:     make(map[string]*ConnectionInfo),
		recentPeers:     make(map[peerKey]*peerActivity),
		blockedInbounds: make(map[string]bool),
		daily:           dailyQuotas{now: time.Now, location: time.Local},
		notifyCh:        make(chan struct{}, 1),
		done:            make(chan struct{}),
	}
	ct.coarseNowSec.Store(time.Now().Unix())
	go ct.clockLoop()
	return ct
}

func (c *ConnTracker) clockLoop() {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-c.done:
			return
		case <-ticker.C:
			c.coarseNowSec.Store(time.Now().Unix())
		}
	}
}

func (c *ConnTracker) Close() {
	c.closeOnce.Do(func() {
		close(c.done)
	})
}

func (c *ConnTracker) nowSec() int64 {
	if now := c.coarseNowSec.Load(); now > 0 {
		return now
	}
	return time.Now().Unix()
}

func (c *ConnTracker) NotifyChan() <-chan struct{} {
	return c.notifyCh
}

func NormalizeAddr(addr netip.Addr) (string, string) {
	addr = addr.Unmap()
	if !addr.IsValid() || addr.IsUnspecified() {
		return "", ""
	}
	raw := addr.String()
	if addr.Is4() {
		return raw, raw
	}
	if addr.Is6() {
		prefix := netip.PrefixFrom(addr, 64).Masked()
		return prefix.String(), raw
	}
	return raw, raw
}

func NormalizeIPString(ipStr string) (string, string) {
	s := strings.TrimSpace(ipStr)
	if s == "" {
		return "", ""
	}
	if host, _, err := net.SplitHostPort(s); err == nil {
		s = host
	}
	s = strings.TrimPrefix(strings.TrimSuffix(s, "]"), "[")
	if zoneIdx := strings.IndexByte(s, '%'); zoneIdx > 0 {
		s = s[:zoneIdx]
	}
	addr, err := netip.ParseAddr(s)
	if err != nil {
		return "", ""
	}
	return NormalizeAddr(addr)
}

func extractMetadataSourceIP(metadata adapter.InboundContext) (string, string) {
	if metadata.Source.IsIP() {
		return NormalizeAddr(metadata.Source.Addr)
	}
	if metadata.Source.Fqdn != "" {
		return NormalizeIPString(metadata.Source.Fqdn)
	}
	return "", ""
}

func (c *ConnTracker) generateConnectionID() string {
	return uuid.Must(uuid.NewV4()).String()
}

func (c *ConnTracker) RoutedConnection(ctx context.Context, conn net.Conn, metadata adapter.InboundContext, matchedRule adapter.Rule, matchOutbound adapter.Outbound) net.Conn {
	connID := c.generateConnectionID()
	normIP, rawIP := extractMetadataSourceIP(metadata)
	now := c.nowSec()
	lastActive := &atomic.Int64{}
	lastActive.Store(now)

	connInfo := &ConnectionInfo{
		ID:         connID,
		Conn:       conn,
		Inbound:    metadata.Inbound,
		User:       metadata.User,
		SourceIP:   normIP,
		RawIP:      rawIP,
		Type:       "tcp",
		LastActive: lastActive,
	}

	if !c.trackConnection(connID, connInfo, now) {
		_ = conn.Close()
		return rejectedConn{conn}
	}
	counters := c.connectionCounters(connInfo)
	return &wrappedConn{
		CounterConn: bufio.NewCounterConn(conn, counters, counters),
		tracker:     c,
		connID:      connID,
	}
}

func (c *ConnTracker) RoutedPacketConnection(ctx context.Context, conn network.PacketConn, metadata adapter.InboundContext, matchedRule adapter.Rule, matchOutbound adapter.Outbound) network.PacketConn {
	connID := c.generateConnectionID()
	normIP, rawIP := extractMetadataSourceIP(metadata)
	now := c.nowSec()
	lastActive := &atomic.Int64{}
	lastActive.Store(now)

	connInfo := &ConnectionInfo{
		ID:         connID,
		PacketConn: conn,
		Inbound:    metadata.Inbound,
		User:       metadata.User,
		SourceIP:   normIP,
		RawIP:      rawIP,
		Type:       "udp",
		LastActive: lastActive,
	}

	if !c.trackConnection(connID, connInfo, now) {
		_ = conn.Close()
		return rejectedPacketConn{conn}
	}
	counters := c.connectionCounters(connInfo)
	return &wrappedPacketConn{
		CounterPacketConn: bufio.NewCounterPacketConn(conn, counters, counters),
		tracker:           c,
		connID:            connID,
	}
}

func (c *ConnTracker) CloseConnByInbound(inbound string) int {
	if inbound == "" {
		return 0
	}
	return c.closeConnections(inbound, "", false)
}

func (c *ConnTracker) BlockInbound(inbound string) {
	if inbound != "" {
		c.closeConnections(inbound, "", true)
	}
}

func (c *ConnTracker) AllowInbound(inbound string) {
	c.access.Lock()
	delete(c.blockedInbounds, inbound)
	c.access.Unlock()
}

func (c *ConnTracker) closeOverQuotaUser(user string) {
	if user != "" {
		c.closeConnections("", user, false)
	}
}

func (c *ConnTracker) closeConnections(inbound, user string, blockInbound bool) int {
	c.access.Lock()
	if user != "" && !c.daily.blocked(user) {
		c.access.Unlock()
		return 0
	}
	if blockInbound {
		c.blockedInbounds[inbound] = true
	}
	matches := func(tag, name string) bool {
		return (inbound == "" || tag == inbound) && (user == "" || name == user)
	}
	var connections []*ConnectionInfo
	for connID, connInfo := range c.connections {
		if matches(connInfo.Inbound, connInfo.User) {
			connections = append(connections, connInfo)
			delete(c.connections, connID)
		}
	}
	for k := range c.recentPeers {
		if matches(k.Inbound, k.User) {
			delete(c.recentPeers, k)
		}
	}
	c.access.Unlock()
	for _, conn := range connections {
		if conn.Conn != nil {
			_ = conn.Conn.Close()
		}
		if conn.PacketConn != nil {
			_ = conn.PacketConn.Close()
		}
	}
	return len(connections)
}

func (c *ConnTracker) ClearPeerHistory(inbound string, user string) {
	c.access.Lock()
	defer c.access.Unlock()
	for k := range c.recentPeers {
		if (inbound == "" || k.Inbound == inbound) && (user == "" || k.User == user) {
			delete(c.recentPeers, k)
		}
	}
}

func (c *ConnTracker) SnapshotActivePeers(activeWindowSec int64, nowSec int64) []PeerActivity {
	if nowSec <= 0 {
		nowSec = c.nowSec()
	}
	if activeWindowSec <= 0 {
		activeWindowSec = 60
	}

	c.access.Lock()
	defer c.access.Unlock()

	activeConns := make(map[peerKey]int)
	for _, connInfo := range c.connections {
		if connInfo.SourceIP == "" || connInfo.Inbound == "" {
			continue
		}
		ts := nowSec
		if connInfo.LastActive != nil {
			if v := connInfo.LastActive.Load(); v > 0 {
				ts = v
			}
		}
		k := peerKey{
			Inbound:      connInfo.Inbound,
			User:         connInfo.User,
			NormalizedIP: connInfo.SourceIP,
		}
		if peer, ok := c.recentPeers[k]; ok {
			if ts > peer.LastActiveSec {
				peer.LastActiveSec = ts
			}
			if connInfo.RawIP != "" {
				peer.RawIP = connInfo.RawIP
			}
		} else {
			c.recentPeers[k] = &peerActivity{
				RawIP:         connInfo.RawIP,
				LastActiveSec: ts,
			}
		}
		if nowSec-ts <= activeWindowSec {
			activeConns[k]++
		}
	}

	expireCutoff := nowSec - activeWindowSec*2
	var result []PeerActivity
	for k, peer := range c.recentPeers {
		conns := activeConns[k]
		if conns == 0 && peer.LastActiveSec < expireCutoff {
			delete(c.recentPeers, k)
			continue
		}
		if nowSec-peer.LastActiveSec <= activeWindowSec || conns > 0 {
			result = append(result, PeerActivity{
				Inbound:       k.Inbound,
				User:          k.User,
				NormalizedIP:  k.NormalizedIP,
				RawIP:         peer.RawIP,
				LastActiveSec: peer.LastActiveSec,
				ActiveConns:   conns,
			})
		}
	}
	return result
}

func (c *ConnTracker) trackConnection(connID string, connInfo *ConnectionInfo, now int64) bool {
	shouldNotify := false

	c.access.Lock()
	if c.blockedInbounds[connInfo.Inbound] || (connInfo.User != "" && c.daily.blocked(connInfo.User)) {
		c.access.Unlock()
		return false
	}
	c.connections[connID] = connInfo
	if connInfo.SourceIP != "" && connInfo.Inbound != "" {
		k := peerKey{
			Inbound:      connInfo.Inbound,
			User:         connInfo.User,
			NormalizedIP: connInfo.SourceIP,
		}
		peer, exists := c.recentPeers[k]
		if !exists {
			c.recentPeers[k] = &peerActivity{
				RawIP:         connInfo.RawIP,
				LastActiveSec: now,
			}
			shouldNotify = true
		} else {
			if now > peer.LastActiveSec {
				peer.LastActiveSec = now
			}
			if connInfo.RawIP != "" {
				peer.RawIP = connInfo.RawIP
			}
		}
	}
	c.access.Unlock()

	if shouldNotify {
		select {
		case c.notifyCh <- struct{}{}:
		default:
		}
	}
	return true
}

func (c *ConnTracker) untrackConnection(connID string) {
	c.access.Lock()
	defer c.access.Unlock()
	if connInfo, ok := c.connections[connID]; ok {
		if connInfo.SourceIP != "" && connInfo.Inbound != "" && connInfo.LastActive != nil {
			k := peerKey{
				Inbound:      connInfo.Inbound,
				User:         connInfo.User,
				NormalizedIP: connInfo.SourceIP,
			}
			ts := connInfo.LastActive.Load()
			if peer, exists := c.recentPeers[k]; exists {
				if ts > peer.LastActiveSec {
					peer.LastActiveSec = ts
				}
			} else if ts > 0 {
				c.recentPeers[k] = &peerActivity{
					RawIP:         connInfo.RawIP,
					LastActiveSec: ts,
				}
			}
		}
		delete(c.connections, connID)
	}
}

func (c *ConnTracker) touchFunc(lastActive *atomic.Int64) network.CountFunc {
	return func(n int64) {
		if n <= 0 {
			return
		}
		now := c.nowSec()
		if lastActive.Load() != now {
			lastActive.Store(now)
		}
	}
}

func (c *ConnTracker) connectionCounters(info *ConnectionInfo) []network.CountFunc {
	counters := []network.CountFunc{c.touchFunc(info.LastActive)}
	if info.User != "" {
		counters = append(counters, func(n int64) { c.countDailyTraffic(info.User, n) })
	}
	return counters
}

type rejectedConn struct{ net.Conn }

func (rejectedConn) Read([]byte) (int, error)  { return 0, net.ErrClosed }
func (rejectedConn) Write([]byte) (int, error) { return 0, net.ErrClosed }

type rejectedPacketConn struct{ network.PacketConn }

func (rejectedPacketConn) ReadPacket(*buf.Buffer) (M.Socksaddr, error) {
	return M.Socksaddr{}, net.ErrClosed
}

func (rejectedPacketConn) WritePacket(buffer *buf.Buffer, _ M.Socksaddr) error {
	buffer.Release()
	return net.ErrClosed
}

type wrappedConn struct {
	*bufio.CounterConn
	tracker *ConnTracker
	connID  string
}

func (w *wrappedConn) Close() error {
	if w.tracker != nil {
		w.tracker.untrackConnection(w.connID)
	}
	return w.CounterConn.Close()
}

type wrappedPacketConn struct {
	*bufio.CounterPacketConn
	tracker *ConnTracker
	connID  string
}

func (w *wrappedPacketConn) Close() error {
	if w.tracker != nil {
		w.tracker.untrackConnection(w.connID)
	}
	return w.CounterPacketConn.Close()
}
