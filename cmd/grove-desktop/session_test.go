//go:build linux && grove_desktop

package main

import (
	"testing"
	"time"
)

func TestSessionDefersOpenUntilWindowReady(t *testing.T) {
	session := newDesktopSession(nil, false)
	defer session.stop()
	callbacks := make(chan func(), 2)
	session.requestOpen()
	session.requestOpen()
	if len(session.openRequests) != 1 {
		t.Fatal("duplicate startup requests were not coalesced")
	}
	session.workers.Go(func() { session.serveOpenRequests(func() { callbacks <- func() { session.completeOpen(func() {}) } }) })
	select {
	case <-callbacks:
		t.Fatal("opened before window readiness")
	case <-time.After(20 * time.Millisecond):
	}
	close(session.windowReady)
	select {
	case complete := <-callbacks:
		if !session.openPending.Load() {
			t.Fatal("request was cleared before the window callback")
		}
		complete()
		if session.openPending.Load() {
			t.Fatal("completed open still prevents tray failure cleanup")
		}
	case <-time.After(time.Second):
		t.Fatal("readiness did not dispatch the buffered open")
	}
}
