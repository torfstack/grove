//go:build linux && grove_desktop

package main

import (
	"testing"
	"time"
)

func TestSessionDefersOpenUntilWindowReady(t *testing.T) {
	session := newDesktopSession(nil, false)
	defer session.stop()
	opened := make(chan struct{}, 2)
	session.requestOpen()
	session.requestOpen()
	if len(session.openRequests) != 1 {
		t.Fatal("duplicate startup requests were not coalesced")
	}
	session.workers.Go(func() { session.serveOpenRequests(func() { opened <- struct{}{} }) })
	select {
	case <-opened:
		t.Fatal("opened before window readiness")
	case <-time.After(20 * time.Millisecond):
	}
	close(session.windowReady)
	select {
	case <-opened:
	case <-time.After(time.Second):
		t.Fatal("readiness did not dispatch the buffered open")
	}
}
