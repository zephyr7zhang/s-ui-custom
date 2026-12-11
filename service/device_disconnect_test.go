package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"testing"
	"time"

	"github.com/alireza0/s-ui/core"
	"github.com/alireza0/s-ui/database"
	"github.com/alireza0/s-ui/database/model"
	"github.com/sagernet/sing-box/adapter"
)

func TestDeviceLimitInvalidatesAndDisconnectsTheEntireNode(t *testing.T) {
	previousCore := corePtr
	corePtr = core.NewCore()
	t.Cleanup(func() { corePtr = previousCore })
	tracker := corePtr.ConnTracker()

	for _, limit := range []int{1, 2, 3, 7} {
		t.Run(fmt.Sprint(limit), func(t *testing.T) {
			setupTestDB(t)
			db := database.GetDB()
			tag := fmt.Sprintf("device-limit-%d", limit)
			node, client := seedTestInboundAndClient(t, tag, limit, "invalidate", "alice")
			t.Cleanup(func() { tracker.AllowInbound(tag) })
			devices := &DeviceService{}

			_, alice := openDeviceTestConnection(t, tracker, tag, "alice")
			_, bob := openDeviceTestConnection(t, tracker, tag, "bob")
			other, otherPeer := openDeviceTestConnection(t, tracker, "other-node", "alice")
			for i := 1; i <= limit+1; i++ {
				exceeded, err := devices.RecordSubAccess(db, SubDeviceInput{
					Client: &client, Inbounds: []model.Inbound{node},
					Hwid: fmt.Sprintf("device-%d", i), RemoteIP: "192.0.2.1",
				})
				if err != nil {
					t.Fatal(err)
				}
				if i <= limit && len(exceeded) != 0 || i > limit && len(exceeded) != 1 {
					t.Fatalf("unexpected limits after %d registrations: %v", i, exceeded)
				}
				if len(exceeded) > 0 {
					if err := devices.EnforceInboundOverLimit(db, node.Id); err != nil {
						t.Fatal(err)
					}
				}
			}
			var stored model.Inbound
			if err := db.First(&stored, node.Id).Error; err != nil || !stored.Invalidated {
				t.Fatalf("node still enabled: %v, %+v", err, stored)
			}
			assertDeviceTestPeerClosed(t, alice)
			assertDeviceTestPeerClosed(t, bob)
			_, denied := openDeviceTestConnection(t, tracker, tag, "alice")
			assertDeviceTestPeerClosed(t, denied)

			_ = other.SetWriteDeadline(time.Now().Add(time.Second))
			done := make(chan error, 1)
			go func() {
				_, err := io.ReadFull(otherPeer, make([]byte, 2))
				done <- err
			}()
			if _, err := other.Write([]byte("ok")); err != nil {
				t.Fatal(err)
			}
			if err := <-done; err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestSavingLowerDeviceLimitImmediatelyInvalidatesNode(t *testing.T) {
	setupTestDB(t)
	db := database.GetDB()
	node, client := seedTestInboundAndClient(t, "lower-limit", 0, "invalidate", "alice")
	devices := &DeviceService{}
	for _, hwid := range []string{"first-device", "second-device"} {
		if _, err := devices.RecordSubAccess(db, SubDeviceInput{
			Client: &client, Inbounds: []model.Inbound{node}, Hwid: hwid,
		}); err != nil {
			t.Fatal(err)
		}
	}
	data := fmt.Appendf(nil, `{"id":%d,"type":"vless","tag":"lower-limit","listen":"::","listen_port":443,"addrs":[],"max_devices":1}`, node.Id)
	if _, err := (&ConfigService{}).Save("inbounds", "edit", data, "", "admin", "localhost"); err != nil {
		t.Fatal(err)
	}
	if err := db.First(&node, node.Id).Error; err != nil {
		t.Fatal(err)
	}
	if !node.Invalidated || node.MaxDevices != 1 {
		t.Fatalf("saved limit did not invalidate the node: %+v", node)
	}
}

func openDeviceTestConnection(t *testing.T, tracker *core.ConnTracker, tag, user string) (net.Conn, net.Conn) {
	t.Helper()
	conn, peer := net.Pipe()
	wrapped := tracker.RoutedConnection(context.Background(), conn, adapter.InboundContext{
		Inbound: tag, User: user,
	}, nil, nil)
	t.Cleanup(func() { _ = wrapped.Close(); _ = peer.Close() })
	return wrapped, peer
}

func assertDeviceTestPeerClosed(t *testing.T, peer net.Conn) {
	t.Helper()
	_ = peer.SetReadDeadline(time.Now().Add(time.Second))
	if _, err := peer.Read(make([]byte, 1)); !errors.Is(err, io.EOF) {
		t.Fatalf("closed session read = %v, want EOF", err)
	}
}
