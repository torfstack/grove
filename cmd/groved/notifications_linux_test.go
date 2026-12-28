package main

import (
	"bufio"
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/torfstack/grove/internal/daemon"
)

type testAlert struct {
	title, body string
	actions     []string
	replace     uint32
}

type testNotifier struct {
	alerts  chan testAlert
	closed  chan uint32
	actions bool
}

func (s *testNotifier) GetCapabilities() ([]string, *dbus.Error) {
	if s.actions {
		return []string{"actions"}, nil
	}
	return nil, nil
}

func (s *testNotifier) Notify(_ string, replace uint32, _ string, title, body string, actions []string, _ map[string]dbus.Variant, _ int32) (uint32, *dbus.Error) {
	s.alerts <- testAlert{title, body, actions, replace}
	return 42, nil
}
func (s *testNotifier) CloseNotification(id uint32) *dbus.Error { s.closed <- id; return nil }

func privateBus(t *testing.T) *dbus.Conn {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "dbus-daemon", "--session", "--nofork", "--print-address=1", "--nopidfile")
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	addr, err := bufio.NewReader(out).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", strings.TrimSpace(addr))
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func TestLinuxNotifications(t *testing.T) {
	for _, actions := range []bool{false, true} {
		conn := privateBus(t)
		ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
		defer cancel()
		var n notifications
		defer n.disconnect()
		p := daemon.Problems{Failure: 1}
		n.update(ctx, p)
		if n.failure.generation != 0 {
			t.Fatal("unavailable service accepted alert")
		}
		server := &testNotifier{alerts: make(chan testAlert, 8), closed: make(chan uint32, 2), actions: actions}
		if err := conn.Export(server, notifyPath, notifyService); err != nil {
			t.Fatal(err)
		}
		if _, err := conn.RequestName(notifyService, dbus.NameFlagDoNotQueue); err != nil {
			t.Fatal(err)
		}
		n.update(ctx, p)
		n.update(ctx, p)
		if len(server.alerts) != 1 {
			t.Fatalf("expected one notification, got %d", len(server.alerts))
		}
		alert := <-server.alerts
		if (len(alert.actions) > 0) != actions || alert.title != "Grove sync failed" || alert.body != "Open Grove to check sync status and recovery." {
			t.Fatalf("wrong failure alert %+v", alert)
		}
		n.update(ctx, daemon.Problems{Failure: 2, Authorization: true})
		if len(server.alerts) != 1 {
			t.Fatal("no authentication alert")
		}
		if a := <-server.alerts; a.replace != 42 || a.title != "Grove needs Google Drive access" {
			t.Fatalf("wrong replacement %+v", a)
		}
		n.update(ctx, daemon.Problems{})
		if len(server.closed) != 1 {
			t.Fatal("resolved alert left open")
		}
		n.update(ctx, daemon.Problems{Conflicts: 3})
		if len(server.alerts) != 1 {
			t.Fatal("no conflict alert")
		}
		if a := <-server.alerts; a.title != "Grove found conflicting changes" || a.replace != 0 {
			t.Fatalf("wrong conflict alert %+v", a)
		}
		if !actions {
			if n.activate(ctx, &dbus.Signal{Sender: n.owner, Path: notifyPath, Name: notifyService + ".NotificationClosed", Body: []any{uint32(42), uint32(2)}}) || n.conflicts.id != 0 {
				t.Fatal("dismissal did not retire notification")
			}
			n.update(ctx, daemon.Problems{Conflicts: 3})
			if len(server.alerts) != 0 {
				t.Fatal("dismissed conflict repeated")
			}
			n.update(ctx, daemon.Problems{})
			n.update(ctx, daemon.Problems{Conflicts: 4})
			if len(server.alerts) != 1 {
				t.Fatal("recurrence suppressed after dismissal")
			}
			continue
		}
		if n.activate(ctx, &dbus.Signal{Sender: ":spoofed", Path: notifyPath, Name: notifyService + ".ActionInvoked", Body: []any{uint32(42), "open"}}) {
			t.Fatal("accepted foreign action")
		}
		if err := conn.Emit(notifyPath, notifyService+".ActionInvoked", uint32(42), "default"); err != nil {
			t.Fatal(err)
		}
		for {
			select {
			case sig, ok := <-n.signals:
				if !ok {
					t.Fatal("notification bus closed")
				}
				if sig.Name != notifyService+".ActionInvoked" {
					continue
				}
				if !n.activate(ctx, sig) || n.activate(ctx, sig) {
					t.Fatal("expected exactly one activation")
				}
			case <-ctx.Done():
				t.Fatal("missing action")
			}
			break
		}
	}
}

func TestMissingBusNeverBlocksDeliveryQueue(t *testing.T) {
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", "unix:path="+t.TempDir()+"/missing")
	publish := notificationSink(t.Context(), "desktop.json")
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := range 1000 {
			publish(daemon.Problems{Failure: uint64(i + 1)})
		}
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("unavailable notification bus blocked sync")
	}
}
