package core

import (
	"context"
	"net"
	"net/netip"
	"testing"
	"time"

	"github.com/sagernet/sing-box/adapter"
	M "github.com/sagernet/sing/common/metadata"
)

func TestNormalizeAddrAndIPString(t *testing.T) {
	norm, raw := NormalizeAddr(netip.MustParseAddr("::ffff:203.0.113.10"))
	if norm != "203.0.113.10" || raw != "203.0.113.10" {
		t.Fatalf("expected IPv4-mapped IPv6 to unwrap to 203.0.113.10, got norm=%q raw=%q", norm, raw)
	}

	norm6a, _ := NormalizeAddr(netip.MustParseAddr("2001:db8:abcd:0012:1111:2222:3333:4444"))
	norm6b, _ := NormalizeAddr(netip.MustParseAddr("2001:db8:abcd:0012:9999:8888:7777:6666"))
	if norm6a != "2001:db8:abcd:12::/64" || norm6a != norm6b {
		t.Fatalf("expected same /64 prefix for IPv6 privacy addresses, got %q and %q", norm6a, norm6b)
	}

	normStr, _ := NormalizeIPString("[2001:db8:1:2:dead:beef::1]:54321")
	if normStr != "2001:db8:1:2::/64" {
		t.Fatalf("unexpected NormalizeIPString output: %q", normStr)
	}
}

func TestConnTrackerTracksUserAndSourceIP(t *testing.T) {
	ct := NewConnTracker()
	defer ct.Close()

	c1, c2 := net.Pipe()
	defer c1.Close()
	defer c2.Close()

	meta := adapter.InboundContext{
		Inbound: "vless-in",
		User:    "alice",
		Source:  M.Socksaddr{Addr: netip.MustParseAddr("::ffff:198.51.100.7"), Port: 40001},
	}

	wrapped := ct.RoutedConnection(context.Background(), c1, meta, nil, nil)
	done := make(chan struct{})
	go func() {
		buf := make([]byte, 16)
		_, _ = c2.Read(buf)
		close(done)
	}()
	if _, err := wrapped.Write([]byte("ping")); err != nil {
		t.Fatalf("wrapped write failed: %v", err)
	}
	<-done

	peers := ct.SnapshotActivePeers(60, time.Now().Unix())
	if len(peers) != 1 {
		t.Fatalf("expected 1 active peer, got %d", len(peers))
	}
	if peers[0].Inbound != "vless-in" || peers[0].User != "alice" || peers[0].NormalizedIP != "198.51.100.7" || peers[0].ActiveConns != 1 {
		t.Fatalf("unexpected peer snapshot: %+v", peers[0])
	}

	if closed := ct.CloseConnByInbound("vless-in"); closed != 1 {
		t.Fatalf("expected 1 connection closed by inbound, got %d", closed)
	}
}

func TestStaleOpenSocketDoesNotAdvanceLastActive(t *testing.T) {
	ct := NewConnTracker()
	defer ct.Close()

	// Set controlled coarse clock at t=1000
	ct.coarseNowSec.Store(1000)
	c1a, c1b := net.Pipe()
	defer c1a.Close()
	defer c1b.Close()

	meta1 := adapter.InboundContext{
		Inbound: "vless-in",
		User:    "alice",
		Source:  M.Socksaddr{Addr: netip.MustParseAddr("198.51.100.1"), Port: 40001},
	}
	w1 := ct.RoutedConnection(context.Background(), c1a, meta1, nil, nil)
	go func() {
		buf := make([]byte, 16)
		_, _ = c1b.Read(buf)
	}()
	_, _ = w1.Write([]byte("hi"))

	// Advance clock to t=1080 while c1 remains open (half-open Wi-Fi socket) and silent,
	// and phone switches to 5G IP 203.0.113.2.
	ct.coarseNowSec.Store(1080)
	c2a, c2b := net.Pipe()
	defer c2a.Close()
	defer c2b.Close()
	meta2 := adapter.InboundContext{
		Inbound: "vless-in",
		User:    "alice",
		Source:  M.Socksaddr{Addr: netip.MustParseAddr("203.0.113.2"), Port: 40002},
	}
	w2 := ct.RoutedConnection(context.Background(), c2a, meta2, nil, nil)
	go func() {
		buf := make([]byte, 16)
		_, _ = c2b.Read(buf)
	}()
	_, _ = w2.Write([]byte("hello"))

	peers := ct.SnapshotActivePeers(60, 1080)
	if len(peers) != 1 || peers[0].NormalizedIP != "203.0.113.2" {
		t.Fatalf("expected only active 5G peer 203.0.113.2 at t=1080, got %+v", peers)
	}
}
