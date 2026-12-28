package main

import (
	"os"
	"testing"
	"time"

	"github.com/torfstack/grove/internal/daemon"
)

func TestWaylandGuestNotice(t *testing.T) {
	if os.Getenv("GROVE_GUEST_TEST") != "1" || os.Getenv("HOME") != "/home/grovefixture" {
		t.Skip("requires disposable Wayland guest")
	}
	var n notifications
	defer n.disconnect()
	for range 10 {
		n.update(t.Context(), daemon.Problems{Failure: 1})
		if n.failure.id != 0 {
			n.update(t.Context(), daemon.Problems{})
			return
		}
		time.Sleep(time.Second)
	}
	t.Fatal("no notification receipt")
}
