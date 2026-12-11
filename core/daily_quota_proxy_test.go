package core

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alireza0/s-ui/database/model"
	"golang.org/x/net/proxy"
)

func TestDailyQuotaThroughSOCKSProxy(t *testing.T) {
	echo, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer echo.Close()
	go func() {
		for {
			conn, err := echo.Accept()
			if err != nil {
				return
			}
			go func() {
				defer conn.Close()
				_, _ = io.Copy(conn, conn)
			}()
		}
	}()

	address, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := address.Addr().(*net.TCPAddr).Port
	proxyAddr := address.Addr().String()
	_ = address.Close()

	node := NewCore()
	tracker := node.ConnTracker()
	var unix atomic.Int64
	unix.Store(time.Date(2026, 12, 11, 23, 59, 59, 0, time.UTC).Unix())
	tracker.daily.mu.Lock()
	originalClock := tracker.daily.now
	tracker.daily.now = func() time.Time { return time.Unix(unix.Load(), 0) }
	tracker.daily.mu.Unlock()
	defer func() {
		tracker.ConfigureDailyQuotas(nil, time.Local, nil)
		tracker.daily.mu.Lock()
		tracker.daily.now = originalClock
		tracker.daily.mu.Unlock()
	}()

	tracker.ConfigureDailyQuotas([]model.Client{
		{Id: 1, Name: "alice", DailyLimit: 32},
		{Id: 2, Name: "bob", DailyLimit: 300},
	}, time.UTC, nil)
	config := fmt.Sprintf(`{
		"log":{"disabled":true},
		"inbounds":[{"type":"socks","tag":"test-daily-quota","listen":"127.0.0.1","listen_port":%d,
			"users":[{"username":"alice","password":"test"},{"username":"bob","password":"test"}]}],
		"outbounds":[{"type":"direct","tag":"direct"}]
	}`, port)
	if err := node.Start([]byte(config)); err != nil {
		t.Fatal(err)
	}
	defer node.Stop()

	dial := func(user string) (net.Conn, error) {
		dialer, err := proxy.SOCKS5("tcp", proxyAddr, &proxy.Auth{User: user, Password: "test"},
			&net.Dialer{Timeout: time.Second})
		if err != nil {
			return nil, err
		}
		ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
		defer cancel()
		return dialer.(proxy.ContextDialer).DialContext(ctx, "tcp", echo.Addr().String())
	}
	alice, err := dial("alice")
	if err != nil {
		t.Fatal(err)
	}
	defer alice.Close()
	bob, err := dial("bob")
	if err != nil {
		t.Fatal(err)
	}
	defer bob.Close()

	checkEcho := func(conn net.Conn) {
		t.Helper()
		_ = conn.SetDeadline(time.Now().Add(2 * time.Second))
		if _, err := conn.Write([]byte("hello")); err != nil {
			t.Fatal(err)
		}
		reply := make([]byte, 5)
		if _, err := io.ReadFull(conn, reply); err != nil || string(reply) != "hello" {
			t.Fatalf("echo = %q, %v", reply, err)
		}
	}
	_ = alice.SetDeadline(time.Now().Add(2 * time.Second))
	if _, err := alice.Write(make([]byte, 32)); err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(io.Discard, alice); err != nil {
		var timeout net.Error
		if errors.As(err, &timeout) && timeout.Timeout() {
			t.Fatal("Alice's connection did not close on exhaustion")
		}
	}
	if used, _ := tracker.DailyUsage("alice"); used < 32 {
		t.Fatalf("Alice used %d bytes, want at least 32", used)
	}
	if retry, err := dial("alice"); err == nil {
		defer retry.Close()
		_ = retry.SetReadDeadline(time.Now().Add(time.Second))
		if _, err := retry.Read(make([]byte, 1)); !errors.Is(err, io.EOF) {
			t.Fatalf("new connection for exhausted user: %v", err)
		}
	}
	checkEcho(bob)

	unix.Add(1)
	tomorrow, err := dial("alice")
	if err != nil {
		t.Fatal(err)
	}
	defer tomorrow.Close()
	checkEcho(tomorrow)
}
