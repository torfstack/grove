package main

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"

	"github.com/torfstack/grove/internal/auth"
	"github.com/torfstack/grove/internal/browser"
	"github.com/torfstack/grove/internal/desktop"
	"github.com/torfstack/grove/internal/syncengine"
	"github.com/torfstack/grove/internal/userpaths"
)

type request struct {
	Shortcut string   `json:"shortcut"`
	Paths    []string `json:"paths"`
	Action   string   `json:"action"`
	Account  int      `json:"account"`
	Key      string   `json:"key"`
}

func main() {
	if !handle(os.Stdin, os.Stdout) {
		os.Exit(1)
	}
}

func handle(input io.Reader, output io.Writer) bool {
	data, err := io.ReadAll(io.LimitReader(input, 8<<20))
	var req request
	if err != nil || len(data) >= 8<<20 || json.Unmarshal(data, &req) != nil || len(req.Paths) == 0 || len(req.Paths) > 4096 {
		return false
	}
	config, err := userpaths.ConfigHome()
	if err != nil {
		return false
	}
	state, err := userpaths.StateHome()
	if err != nil {
		return false
	}
	connections := map[int]*desktop.Setup{}
	matches := map[string]desktop.FileBadge{}
	for _, number := range []int{1, 2} {
		setup, err := desktop.NewAccount(config, state, "/usr/bin/groved", number, auth.Service{}, syncengine.Service{})
		if err != nil {
			continue
		}
		connections[number] = setup
		for path, badge := range setup.FileBadges(req.Paths, number) {
			if _, duplicate := matches[path]; duplicate {
				return false
			}
			matches[path] = badge
		}
	}
	if req.Action == "" {
		return json.NewEncoder(output).Encode(matches) == nil
	}
	if len(req.Paths) != 1 {
		return false
	}
	badge, ok := matches[req.Paths[0]]
	if !ok || badge.Account != req.Account || badge.Key != req.Key {
		return false
	}
	switch req.Action {
	case "open-shared", "keep-offline", "stop-offline":
		return sharedAction(connections[badge.Account], req, badge)
	case "status":
		binary := filepath.Join("/usr/bin", "grove-desktop")
		cmd := exec.Command(binary, "--status", "--account", strconv.Itoa(badge.Account))
		if cmd.Start() != nil {
			return false
		}
		return cmd.Process.Release() == nil
	case "sync":
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		return badge.CanSync && connections[badge.Account].RequestFileSync(ctx, badge.Key) == nil
	}
	return false
}

func sharedAction(setup *desktop.Setup, req request, badge desktop.FileBadge) bool {
	if req.Shortcut == "" || req.Shortcut != badge.Shortcut {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	if req.Action == "open-shared" {
		return setup.OpenShortcut(ctx, badge.Key, req.Shortcut, browser.Open) == nil
	}
	keep := req.Action == "keep-offline"
	if !badge.CanSync || badge.SharedWrites || keep == badge.Offline {
		return false
	}
	change := desktop.Change{Action: "shortcut", ShortcutKey: req.Shortcut, KeepOffline: keep}
	if err := setup.ChangeForConnection(ctx, badge.Key, change); err != nil {
		return false
	}
	if keep {
		return setup.RequestFileSync(ctx, badge.Key) == nil
	}
	return true
}
