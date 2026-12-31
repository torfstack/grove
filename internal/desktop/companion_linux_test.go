package desktop

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/torfstack/grove/internal/privatefs"
	"github.com/torfstack/grove/internal/syncengine"
)

func TestOpenFolderBinding(t *testing.T) {
	f := connected(t)
	saved := f.saved
	destination := saved.Request.Destination + " with spaces"
	saved.Request.Destination = destination
	saved.ProfileDir = filepath.Join(f.dir, "folder-profile")
	f.configRoot = f.dir
	write := func(path string, value any) {
		t.Helper()
		if err := privatefs.WriteJSON(path, value); err != nil {
			t.Fatal(err)
		}
	}
	write(f.recordPath(), saved)
	pin := filepath.Join(f.configRoot, "accounts.json")
	write(pin, struct{ RegistryDir string }{saved.RegistryDir})
	if _, err := f.engine.Run(f.ctx, profileOptions(saved, f.token(saved))); err != nil {
		t.Fatal(err)
	}
	key := connectionKey(saved)
	var opened []string
	open := func(_ context.Context, path string) error {
		opened = append(opened, path)
		return nil
	}
	if err := f.OpenFolder(f.ctx, key, open); err != nil || len(opened) != 1 || opened[0] != destination {
		t.Fatal("verified root was not dispatched exactly once", err)
	}
	reject := func(key string) {
		t.Helper()
		opened = nil
		if err := f.OpenFolder(f.ctx, key, open); err == nil || len(opened) != 0 {
			t.Fatal("unverified root was accepted")
		}
	}
	reject("")
	reject("stale")
	replacement := saved
	replacement.Request.Destination = filepath.Join(f.dir, "unregistered folder")
	if err := os.Mkdir(replacement.Request.Destination, 0700); err != nil {
		t.Fatal(err)
	}
	write(f.recordPath(), replacement)
	reject(key)
	reject(connectionKey(replacement))
	pending := saved
	pending.Complete = false
	write(f.recordPath(), pending)
	if view := f.Status(f.ctx); view.Stage != "service" || view.ConnectionKey != key {
		t.Fatal("prepared profile identity missing")
	}
	reject(key)
	pending.Disconnecting = true
	write(f.recordPath(), pending)
	reject(key)
	write(f.recordPath(), saved)
	write(pin, struct{ RegistryDir string }{filepath.Join(f.dir, "different")})
	reject(key)
	write(pin, struct{ RegistryDir string }{saved.RegistryDir})
	registry := filepath.Join(saved.RegistryDir, "registry.json")
	if err := os.Rename(registry, registry+".saved"); err != nil {
		t.Fatal(err)
	}
	reject(key)
	if err := os.Rename(registry+".saved", registry); err != nil {
		t.Fatal(err)
	}
	moved := destination + ".moved"
	if err := os.Rename(destination, moved); err != nil {
		t.Fatal(err)
	}
	reject(key)
	if err := os.Symlink(moved, destination); err != nil {
		t.Fatal(err)
	}
	reject(key)
}

func TestOtherConfigured(t *testing.T) {
	for instance, sibling := range map[string]string{"desktop": "desktop2", "desktop2": "desktop"} {
		t.Run(instance, func(t *testing.T) {
			root := t.TempDir()
			s := &Setup{configRoot: root, dir: filepath.Join(root, instance), instance: instance}
			peer := filepath.Join(root, sibling, "setup.json")
			if s.Status(t.Context()).OtherConfigured {
				t.Fatal("absent sibling counted as configured")
			}
			saved := record{Version: 2, Prepared: true, Complete: true, ProfileDir: filepath.Join(root, "profile"),
				RegistryDir: filepath.Join(root, "registry"), Request: Request{RootID: "my-drive", Destination: filepath.Join(root, "local")}}
			if err := privatefs.WriteJSON(peer, saved); err != nil {
				t.Fatal(err)
			}
			if !s.Status(t.Context()).OtherConfigured {
				t.Fatal("configured sibling not detected")
			}
			if err := os.WriteFile(peer, []byte("unreadable record"), 0600); err != nil {
				t.Fatal(err)
			}
			if !s.Status(t.Context()).OtherConfigured {
				t.Fatal("uncertain sibling did not preserve numbered identity")
			}
		})
	}
}

func TestActivityForConnection(t *testing.T) {
	f := connected(t)
	saved := f.saved
	key := connectionKey(saved)
	if _, err := f.ActivityForConnection(key); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"blank", "disconnected", "replaced"} {
		t.Run(name, func(t *testing.T) {
			current := saved
			request := key
			switch name {
			case "blank":
				request = ""
			case "disconnected":
				current.Complete = false
				current.Disconnecting = true
			case "replaced":
				current.Generation = "0123456789abcdef0123456789abcdef"
			}
			if err := privatefs.WriteJSON(f.recordPath(), current); err != nil {
				t.Fatal(err)
			}
			if name == "replaced" {
				replacementKey := connectionKey(current)
				if replacementKey == key {
					t.Fatal("replacement did not change the connection key")
				}
				if _, err := f.ActivityForConnection(replacementKey); err != nil {
					t.Fatal("replacement key rejected:", err)
				}
			}
			if rows, err := f.ActivityForConnection(request); err == nil || len(rows) != 0 {
				t.Fatal("returned activity for an invalid connection")
			}
		})
	}
}

func TestChangeForConnection(t *testing.T) {
	f := connected(t)
	key := connectionKey(f.saved)
	if err := f.ChangeForConnection(f.ctx, key, Change{Action: "show-unchanged"}); err != nil {
		t.Fatal(err)
	}
	saved, err := f.readRecord()
	if err != nil || !saved.ShowUnchanged {
		t.Fatal("verified change was not saved", err)
	}
	saved.Request.Destination += "-replacement"
	if err := privatefs.WriteExistingJSON(f.recordPath(), saved); err != nil {
		t.Fatal(err)
	}
	for _, stale := range []string{"", key} {
		if err := f.ChangeForConnection(f.ctx, stale, Change{Action: "hide-unchanged"}); err == nil {
			t.Fatal("accepted unverified connection")
		}
		if err := f.ChangeForConnection(f.ctx, stale, Change{Action: "resolve", Resolution: &Resolution{Confirmed: true}}); err == nil || err.Error() != "desktop account changed" {
			t.Fatal("unverified conflict reached profile validation", err)
		}
		if current, err := f.readRecord(); err != nil || !current.ShowUnchanged {
			t.Fatal("unverified change altered settings", err)
		}
	}
}

func TestReviewedSelectionRevision(t *testing.T) {
	s, _, profile, req := desktopFixture(t)
	ctx := t.Context()
	saved, err := s.readRecord()
	if err != nil {
		t.Fatal(err)
	}
	state := syncengine.State{Version: 2, PopulationComplete: true, Binding: syncengine.Binding{
		RemoteRoot: req.RootID, LocalDir: req.Destination, TokenFile: s.token(saved),
	}}
	if err := privatefs.WriteJSON(filepath.Join(profile, "state.json"), state); err != nil {
		t.Fatal(err)
	}
	view, err := s.Folders(ctx)
	if err != nil || view.Revision == "" {
		t.Fatal("no selection revision", err)
	}
	change := Change{Action: "folders", FolderIDs: []string{"A"}, SelectionRevision: view.Revision}
	if err := s.ChangeForConnection(ctx, connectionKey(saved), change); err != nil {
		t.Fatal(err)
	}
	if status := s.Status(ctx); !status.NeedsDownload || !status.Sync.Profile.PopulationComplete {
		t.Fatal("pending folder download missing from completed profile")
	}
	change.FolderIDs = nil
	if err := s.ChangeForConnection(ctx, connectionKey(saved), change); err == nil {
		t.Fatal("obsolete review widened selection")
	}
	current, err := s.Folders(ctx)
	if err != nil || current.All || len(current.Selected) != 1 || current.Selected[0] != "A" {
		t.Fatal("selection changed", err)
	}
}
