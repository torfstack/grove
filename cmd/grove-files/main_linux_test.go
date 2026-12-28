package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/torfstack/grove/internal/desktop"
	"github.com/torfstack/grove/internal/privatefs"
	"github.com/torfstack/grove/internal/syncengine"
)

func TestAccountBoundFiles(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	registry := filepath.Join(home, "registry")
	write := func(path string, data any) {
		if err := privatefs.WriteJSON(path, data); err != nil {
			t.Fatal(err)
		}
	}
	pin := filepath.Join(home, "config", "grove", "accounts.json")
	write(pin, map[string]string{"RegistryDir": registry})
	var paths []string
	var entries []map[string]string
	for _, name := range []string{"desktop", "desktop2"} {
		root := filepath.Join(home, "data", name)
		cfg := filepath.Join(home, "config", "grove", name)
		profile := filepath.Join(home, "profiles", name)
		if err := os.MkdirAll(root, 0700); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, root)
		entries = append(entries, map[string]string{"profile": profile, "destination": root})
		write(filepath.Join(cfg, "setup.json"), map[string]any{"Version": 2, "Complete": true, "Prepared": true, "Request": map[string]string{"RootID": "root", "Destination": root}, "ProfileDir": profile, "RegistryDir": registry})
		write(filepath.Join(profile, "state.json"), syncengine.State{Version: 2, Binding: syncengine.Binding{LocalDir: root, TokenFile: filepath.Join(cfg, "token.json"), RemoteRoot: "root"}})
	}
	write(filepath.Join(registry, "registry.json"), map[string]any{"version": 1, "entries": entries})
	call := func(req request) (map[string]desktop.FileBadge, bool) {
		var input, output bytes.Buffer
		if err := json.NewEncoder(&input).Encode(req); err != nil {
			t.Fatal(err)
		}
		ok := handle(&input, &output)
		var badges map[string]desktop.FileBadge
		if ok && req.Action == "" {
			if err := json.Unmarshal(output.Bytes(), &badges); err != nil {
				t.Fatal(err)
			}
		}
		return badges, ok
	}
	badges, ok := call(request{Paths: append(paths, home, paths[0]+"-copy")})
	if !ok || len(badges) != 2 {
		t.Fatal("missing or unrelated paths")
	}
	for i, path := range paths {
		badge := badges[path]
		if badge.Account != i+1 || badge.Status != "offline" || badge.CanSync || badge.Key == "" {
			t.Fatal("incorrect offline account")
		}
		for _, req := range []request{
			{Paths: []string{path}, Action: "sync", Account: i + 1, Key: badge.Key},
			{Paths: []string{path}, Action: "status", Account: i + 1, Key: "stale"},
			{Paths: []string{path}, Action: "status", Account: 2 - i, Key: badge.Key},
			{Paths: paths, Action: "status", Account: i + 1, Key: badge.Key},
		} {
			if _, ok := call(req); ok {
				t.Fatal("accepted invalid action")
			}
		}
	}
	write(pin, map[string]string{"RegistryDir": registry + "-other"})
	if stale, ok := call(request{Paths: paths}); !ok || len(stale) != 0 {
		t.Fatal("used stale account registry")
	}
	write(pin, map[string]string{"RegistryDir": registry})
	if err := os.Remove(filepath.Join(home, "config", "grove", "desktop", "setup.json")); err != nil {
		t.Fatal(err)
	}
	badges, ok = call(request{Paths: paths})
	if !ok || len(badges) != 1 || badges[paths[1]].Account != 2 {
		t.Fatal("disconnection affected other account")
	}
}
