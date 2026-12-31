package desktop

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/torfstack/grove/internal/auth"
	"github.com/torfstack/grove/internal/privatefs"
	"github.com/torfstack/grove/internal/syncengine"
)

func resetFixture(t *testing.T) (*accountFixture, Account) {
	t.Helper()
	f := connected(t)
	f.configRoot = f.dir
	if err := privatefs.WriteJSON(filepath.Join(f.configRoot, "accounts.json"), struct{ RegistryDir string }{f.saved.RegistryDir}); err != nil {
		t.Fatal(err)
	}
	m := f.managerFixture
	command := m.command
	m.command = func(ctx context.Context, action string, args ...string) ([]byte, error) {
		if action == "daemon-reload" {
			return nil, nil
		}
		if _, err := os.Lstat(m.unitPath); action == "show" && errors.Is(err, os.ErrNotExist) {
			return []byte("LoadState=not-found\nActiveState=inactive\nMainPID=0\n"), nil
		}
		return command(ctx, action, args...)
	}
	review, err := f.Account(f.ctx)
	if err != nil {
		t.Fatal(err)
	}
	return f, review
}

func TestResetGrove(t *testing.T) {
	f, a := resetFixture(t)
	saved := f.saved
	sibling := saved
	sibling.ProfileDir = filepath.Join(f.dir, "sibling")
	sibling.Request.Destination = filepath.Join(t.TempDir(), "other")
	opts := profileOptions(sibling, filepath.Join(f.dir, "sibling-token"))
	if _, err := f.engine.Run(f.ctx, opts); err != nil {
		t.Fatal(err)
	}
	extra := filepath.Join(saved.ProfileDir, "keep")
	if err := os.WriteFile(extra, []byte("mine"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := privatefs.WriteJSON(filepath.Join(saved.ProfileDir, "activity.json"), map[string]any{"events": []string{}}); err != nil {
		t.Fatal(err)
	}
	if err := f.Reset(f.ctx, a, true); err != nil {
		t.Fatal(err)
	}
	if f.active || f.enabled {
		t.Fatal("service still enabled or running")
	}
	for _, p := range []string{f.managerFixture.configPath, f.token(saved), f.managerFixture.unitPath, filepath.Join(saved.ProfileDir, "activity.json")} {
		if _, err := os.Lstat(p); !errors.Is(err, os.ErrNotExist) {
			t.Fatal("left desktop state", filepath.Base(p))
		}
	}
	for _, p := range []string{extra, f.clientPath, filepath.Join(a.Destination, "A", "child")} {
		if _, err := os.Stat(p); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := f.engine.InspectProfile(f.ctx, saved.ProfileDir); err == nil {
		t.Fatal("retired profile can still run")
	}
	if v := f.Status(f.ctx); v.Stage != "setup" || v.SignedIn || v.TwoWay || v.Draft != nil || v.ShowUnchanged {
		t.Fatal("expected first run")
	}
	if err := f.Reset(f.ctx, a, true); err == nil {
		t.Fatal("replayed reset")
	}
	if !syncengine.HasRegisteredBinding(sibling.ProfileDir, sibling.RegistryDir, syncengine.Binding{LocalDir: opts.LocalDir, RemoteRoot: opts.RemoteRoot, TokenFile: opts.TokenFile}) {
		t.Fatal("lost sibling registration")
	}
	next, err := f.readRecord()
	if err != nil || next.Generation == "" || next.RegistryDir != saved.RegistryDir {
		t.Fatal("generation or registry lost")
	}
	fresh := profileOptions(saved, f.token(next))
	fresh.ProfileDir = f.defaultProfile(next)
	if err := f.engine.PrepareDownload(f.ctx, fresh); err == nil {
		t.Fatal("reused nonempty folder")
	}
	if err := os.Rename(a.Destination, a.Destination+".kept"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(a.Destination, 0700); err != nil {
		t.Fatal(err)
	}
	if err := f.engine.PrepareDownload(f.ctx, fresh); err != nil {
		t.Fatal(err)
	}
}

func TestResetRefusals(t *testing.T) {
	for _, name := range []string{"cancel", "stale", "service", "busy", "pending", "registry", "link", "credentials"} {
		t.Run(name, func(t *testing.T) {
			f, a := resetFixture(t)
			switch name {
			case "stale":
				a.ConnectionKey = "obsolete"
			case "service":
				f.failStop = true
			case "busy":
				lock, err := privatefs.AcquireLease(filepath.Join(f.saved.ProfileDir, "profile.lock"))
				if err != nil {
					t.Fatal(err)
				}
				defer func() { _ = lock.Close() }()
			case "pending":
				path := filepath.Join(f.saved.ProfileDir, "state.json")
				var state syncengine.State
				if err := privatefs.ReadJSON(path, &state); err != nil {
					t.Fatal(err)
				}
				state.PopulationComplete = false
				if err := privatefs.WriteJSON(path, state); err != nil {
					t.Fatal(err)
				}
			case "registry":
				if err := privatefs.WriteJSON(filepath.Join(f.saved.RegistryDir, "registry.json"), map[string]int{"version": 1}); err != nil {
					t.Fatal(err)
				}
			case "link":
				if err := os.Symlink(f.clientPath, filepath.Join(f.saved.ProfileDir, "activity.json")); err != nil {
					t.Fatal(err)
				}
			case "credentials":
				f.transport.email = "changed@example.invalid"
			}
			if f.Reset(f.ctx, a, name != "cancel") == nil || !f.active || !f.enabled {
				t.Fatal("unsafe reset")
			}
			if _, err := auth.LoadRecord(f.token(f.saved)); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestResetResume(t *testing.T) {
	f, a := resetFixture(t)
	m := f.managerFixture
	cmd := m.command
	m.command = func(ctx context.Context, action string, args ...string) ([]byte, error) {
		if action == "daemon-reload" {
			return nil, errors.New("unavailable")
		}
		return cmd(ctx, action, args...)
	}
	if err := f.Reset(f.ctx, a, true); err == nil {
		t.Fatal("lost reload failure")
	}
	v := f.Status(f.ctx)
	if v.Stage != "reset" || v.ResetKey != a.ConnectionKey || f.Disconnect(f.ctx, Account{}, true) == nil || f.Retry(f.ctx) == nil || f.SignIn(f.ctx, f.clientPath, false) == nil {
		t.Fatal("unsafe interrupted reset")
	}
	if err := os.Rename(a.Destination, a.Destination+".kept"); err != nil {
		t.Fatal(err)
	}
	replacement := profileOptions(f.saved, filepath.Join(f.dir, "another-token"))
	replacement.ProfileDir = filepath.Join(f.dir, "another-profile")
	if err := f.engine.PrepareDownload(f.ctx, replacement); err != nil {
		t.Fatal(err)
	}
	m.command = cmd
	if err := f.Reset(f.ctx, Account{ConnectionKey: v.ResetKey}, true); err != nil {
		t.Fatal(err)
	}
	if f.Status(f.ctx).Stage != "setup" {
		t.Fatal("did not return to first run")
	}
	binding := syncengine.Binding{LocalDir: replacement.LocalDir, RemoteRoot: replacement.RemoteRoot, TokenFile: replacement.TokenFile}
	if !syncengine.HasRegisteredBinding(replacement.ProfileDir, f.saved.RegistryDir, binding) {
		t.Fatal("retry removed the new owner's reservation")
	}
}

func TestResetRegistryContention(t *testing.T) {
	f, a := resetFixture(t)
	lock, err := privatefs.AcquireLease(filepath.Join(f.saved.RegistryDir, "registry.lock"))
	if err != nil {
		t.Fatal(err)
	}
	err = f.Reset(f.ctx, a, true)
	if closeErr := lock.Close(); closeErr != nil {
		t.Fatal(closeErr)
	}
	if !errors.Is(err, privatefs.ErrLocked) || f.Status(f.ctx).Stage != "reset" {
		t.Fatalf("lost interrupted reset: %v", err)
	}
	binding := syncengine.Binding{LocalDir: a.Destination, RemoteRoot: f.saved.Request.RootID, TokenFile: f.token(f.saved)}
	if !syncengine.HasRegisteredBinding(f.saved.ProfileDir, f.saved.RegistryDir, binding) {
		t.Fatal("released a live profile")
	}
	if err := f.Reset(f.ctx, Account{ConnectionKey: "wrong"}, true); err == nil {
		t.Fatal("stale confirmation resumed a different reset")
	}
	if err := f.Reset(f.ctx, Account{ConnectionKey: a.ConnectionKey}, true); err != nil {
		t.Fatal(err)
	}
}

func TestResetFailedUnit(t *testing.T) {
	f, a := resetFixture(t)
	f.active = false
	m := f.managerFixture
	command := m.command
	failed := true
	m.command = func(ctx context.Context, action string, args ...string) ([]byte, error) {
		if action == "reset-failed" {
			if len(args) != 1 || args[0] != filepath.Base(m.unitPath) || f.enabled {
				t.Fatal("wrong failed unit")
			}
			failed = false
			return nil, nil
		}
		out, err := command(ctx, action, args...)
		if action == "show" && failed {
			out = bytes.ReplaceAll(out, []byte("ActiveState=inactive"), []byte("ActiveState=failed"))
		}
		return out, err
	}
	if err := f.Reset(f.ctx, a, true); err != nil || failed {
		t.Fatal("failed service was not cleared", err)
	}
}
