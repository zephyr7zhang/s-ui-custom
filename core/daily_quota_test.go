package core

import (
	"context"
	"errors"
	"io"
	"net"
	"testing"
	"time"

	"github.com/alireza0/s-ui/database/model"
	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing/common/buf"
	M "github.com/sagernet/sing/common/metadata"
	"github.com/sagernet/sing/common/network"
)

func TestDailyQuotaCutsOffOnlyTheUserAndResetsAtMidnight(t *testing.T) {
	loc := time.FixedZone("panel", 8*60*60)
	now := time.Date(2026, 12, 11, 23, 59, 59, 0, loc)
	tracker := NewConnTracker()
	t.Cleanup(tracker.Close)
	tracker.daily.now = func() time.Time { return now }

	clients := []model.Client{
		{Id: 1, Name: "alice", DailyLimit: 10},
		{Id: 2, Name: "bob", DailyLimit: 100},
	}
	saved := make(map[uint]DailyUsage)
	store := func(batch []DailyUsage) error {
		for _, usage := range batch {
			saved[usage.ClientID] = usage
		}
		return nil
	}
	tracker.ConfigureDailyQuotas(clients, loc, store)

	alice, alicePeer := quotaTestConnection(t, tracker, "shared", "alice")
	_, aliceOther := quotaTestConnection(t, tracker, "another-node", "alice")
	bob, bobPeer := quotaTestConnection(t, tracker, "shared", "bob")

	// Include both directions and both transports in the user's quota.
	go func() { _, _ = alicePeer.Write([]byte("four")) }()
	if _, err := io.ReadFull(alice, make([]byte, 4)); err != nil {
		t.Fatal(err)
	}
	sendQuotaTestData(t, alice, alicePeer, "four")
	wire := &quotaTestPacketConn{}
	packetConn := tracker.RoutedPacketConnection(context.Background(), wire,
		adapter.InboundContext{Inbound: "shared", User: "alice"}, nil, nil)
	packet := buf.NewSize(2)
	_, _ = packet.Write([]byte("ok"))
	if err := packetConn.WritePacket(packet, M.Socksaddr{}); err != nil {
		t.Fatal(err)
	}
	if !wire.closed {
		t.Fatal("Alice's UDP session stayed open after exhausting quota")
	}
	assertQuotaTestPeerClosed(t, alicePeer)
	assertQuotaTestPeerClosed(t, aliceOther)
	sendQuotaTestData(t, bob, bobPeer, "bob")
	if used, _ := tracker.DailyUsage("bob"); used != 3 {
		t.Fatalf("Bob used %d bytes, want 3", used)
	}
	usage := saved[1]
	if usage.Bytes != 10 || usage.Day != 20261211 {
		t.Fatalf("expected synchronously saved exhausted quota, got %+v", usage)
	}

	_, denied := quotaTestConnection(t, tracker, "shared", "alice")
	assertQuotaTestPeerClosed(t, denied)

	restarted := NewConnTracker()
	t.Cleanup(restarted.Close)
	restarted.daily.now = func() time.Time { return now }
	clients[0].DailyUsed, clients[0].DailyDay = usage.Bytes, usage.Day
	restarted.ConfigureDailyQuotas(clients, loc, store)
	_, deniedAfterRestart := quotaTestConnection(t, restarted, "shared", "alice")
	assertQuotaTestPeerClosed(t, deniedAfterRestart)

	now = now.Add(time.Second)
	if used, _ := restarted.DailyUsage("alice"); used != 0 {
		t.Fatalf("used after local midnight = %d, want 0", used)
	}
	active, peer := quotaTestConnection(t, restarted, "shared", "alice")
	sendQuotaTestData(t, active, peer, "next")
	if used, _ := restarted.DailyUsage("alice"); used != 4 {
		t.Fatalf("new day usage = %d, want 4", used)
	}
}

func TestUpdatingDailyQuotaRetainsUsageAndCanUnblock(t *testing.T) {
	tracker := NewConnTracker()
	t.Cleanup(tracker.Close)
	clients := []model.Client{{Id: 1, Name: "alice"}}
	tracker.ConfigureDailyQuotas(clients, time.Local, nil)
	first, peer := quotaTestConnection(t, tracker, "node", "alice")
	sendQuotaTestData(t, first, peer, "used")

	clients[0].DailyLimit = 4
	tracker.ConfigureDailyQuotas(clients, time.Local, nil)
	assertQuotaTestPeerClosed(t, peer)

	clients[0].DailyLimit = 8
	tracker.ConfigureDailyQuotas(clients, time.Local, nil)
	next, nextPeer := quotaTestConnection(t, tracker, "node", "alice")
	sendQuotaTestData(t, next, nextPeer, "four")
	assertQuotaTestPeerClosed(t, nextPeer)
}

func quotaTestConnection(t *testing.T, tracker *ConnTracker, tag, user string) (net.Conn, net.Conn) {
	t.Helper()
	wrapped, peer := net.Pipe()
	metadata := adapter.InboundContext{Inbound: tag, User: user}
	conn := tracker.RoutedConnection(context.Background(), wrapped, metadata, nil, nil)
	t.Cleanup(func() { _ = conn.Close(); _ = peer.Close() })
	return conn, peer
}

func sendQuotaTestData(t *testing.T, conn, peer net.Conn, data string) {
	t.Helper()
	_ = conn.SetWriteDeadline(time.Now().Add(time.Second))
	result := make(chan error, 1)
	go func() {
		_, err := io.ReadFull(peer, make([]byte, len(data)))
		result <- err
	}()
	if n, err := io.WriteString(conn, data); n != len(data) || err != nil {
		t.Fatalf("write = %d, %v", n, err)
	}
	if err := <-result; err != nil {
		t.Fatal(err)
	}
}

func assertQuotaTestPeerClosed(t *testing.T, peer net.Conn) {
	t.Helper()
	_ = peer.SetReadDeadline(time.Now().Add(time.Second))
	if _, err := peer.Read(make([]byte, 1)); !errors.Is(err, io.EOF) {
		t.Fatalf("closed session read = %v, want EOF", err)
	}
}

type quotaTestPacketConn struct {
	network.PacketConn
	closed bool
}

func (c *quotaTestPacketConn) WritePacket(b *buf.Buffer, _ M.Socksaddr) error {
	b.Release()
	return nil
}

func (c *quotaTestPacketConn) Close() error {
	c.closed = true
	return nil
}
