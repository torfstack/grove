package tray

import (
	"os"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/prop"
)

func TestEmbeddedTrayActivationAndHost(t *testing.T) {
	addr := NewTestBus(t)
	events := make(chan bool, 4)
	ctx := testContext(t)
	bus, err := openBus(ctx, Options{ProfileDir: t.TempDir(), OpenWindow: func() {}, HostChanged: func(ready bool) { events <- ready }}, testConn(t, addr))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = bus.Close() }()
	watcher := testConn(t, addr)
	props, err := prop.Export(watcher, "/StatusNotifierWatcher", prop.Map{
		watcherName: {"IsStatusNotifierHostRegistered": {Value: false, Emit: prop.EmitTrue}},
	})
	if err != nil {
		t.Fatal(err)
	}
	awaitRegistration(t, watchOn(t, watcher, nil))
	select {
	case <-events:
		t.Fatal("watcher without a host reported available")
	case <-time.After(100 * time.Millisecond):
	}
	props.SetMust(watcherName, "IsStatusNotifierHostRegistered", true)
	select {
	case state := <-events:
		if !state {
			t.Fatal("host registration reported unavailable")
		}
	case <-ctx.Done():
		t.Fatal("host was never detected")
	}
	if err := (&itemMethods{bus}).Activate(0, 0); err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-bus.Actions():
		if got != ActionOpen {
			t.Fatalf("activation = %v", got)
		}
	case <-ctx.Done():
		t.Fatal("activation was not queued")
	}
	if err := watcher.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case state := <-events:
		if state {
			t.Fatal("watcher loss reported available")
		}
	case <-ctx.Done():
		t.Fatal("watcher loss was not observed")
	}
}

func TestGuestWatcher(t *testing.T) {
	if os.Getenv("GROVE_GUEST_TEST") != "1" {
		t.Skip("requires disposable guest")
	}
	c, err := dbus.ConnectSessionBus()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	if _, err := prop.Export(c, "/StatusNotifierWatcher", prop.Map{
		watcherName: {"IsStatusNotifierHostRegistered": {Value: true, Emit: prop.EmitTrue}},
	}); err != nil {
		t.Fatal(err)
	}
	w := watchOn(t, c, nil)
	if path := <-w.registered; path != "/StatusNotifierItem" {
		t.Fatal("unexpected item")
	}
	if err := os.WriteFile("/run/grove-fixture/registered", nil, 0600); err != nil {
		t.Fatal(err)
	}
	<-c.Context().Done()
}
