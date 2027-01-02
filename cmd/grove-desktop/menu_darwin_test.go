//go:build grove_desktop && grove_sync && !grove_preview

package main

import (
	"testing"

	"github.com/torfstack/grove/internal/daemon"
	"github.com/torfstack/grove/internal/desktop"
	"github.com/torfstack/grove/internal/tray"
)

func TestMacMenuState(t *testing.T) {
	var memory tray.Memory
	status := desktop.MacMenuStatus{Status: desktop.Status{Stage: "setup"}}
	if state := menuState(&memory, status); state.stop || state.sync || state.toggle != "" {
		t.Fatal("setup offered controls")
	}
	status.Stage = "ready"
	status.Service = "active"
	status.ConnectionKey = "one"
	status.Sync = daemon.StatusReport{Owner: "active", ProfileState: "available", Profile: &daemon.ProfileView{PopulationComplete: true}, LastRecorded: &daemon.Observation{Phase: "waiting"}}
	state := menuState(&memory, status)
	if !state.stop || !state.sync || state.toggle != "pause" || state.icon != "grove-idle" {
		t.Fatalf("running: %+v", state)
	}
	status.Paused = true
	status.Sync.LastRecorded.Phase = "paused"
	state = menuState(&memory, status)
	if !state.stop || state.sync || state.toggle != "resume" || state.icon != "grove-paused" {
		t.Fatalf("paused: %+v", state)
	}
	status.Service = "unavailable"
	state = menuState(&memory, status)
	if state.stop || state.sync || state.toggle != "" || state.icon != "grove-attention" {
		t.Fatal("offered controls for foreign job")
	}
	status.Service = "inactive"
	status.Sync.Owner = "inactive"
	state = menuState(&memory, status)
	if state.stop || state.sync || state.toggle != "" || state.icon != "grove-stopped" {
		t.Fatal("invalid stopped state")
	}
	status.CanUnload = true
	state = menuState(&memory, status)
	if !state.stop || state.sync || state.toggle != "" || !state.finishStop {
		t.Fatal("cannot finish interrupted stop")
	}
	status.Sync.Owner = "active"
	if menuState(&memory, status).stop {
		t.Fatal("offered unload with conflicting owner")
	}
}
