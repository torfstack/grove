package syncengine

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/torfstack/grove/internal/privatefs"
)

func fileManagerFixture(t *testing.T, home string) (string, string, Binding) {
	t.Helper()
	dir := filepath.Join(home, ".config/grove/desktop2")
	profile := filepath.Join(home, ".local/state/grove/profiles/desktop2")
	registry := filepath.Join(home, ".local/state/grove/destinations")
	root := filepath.Join(home, "Files")
	for _, p := range []string{dir, profile, registry, root} {
		if err := os.MkdirAll(p, 0700); err != nil {
			t.Fatal(err)
		}
	}
	write := func(path string, data any) {
		if err := privatefs.WriteJSON(path, data); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(home, ".config/grove/accounts.json"), map[string]string{"RegistryDir": registry})
	write(filepath.Join(dir, "setup.json"), map[string]any{"Version": 2, "Complete": true, "Prepared": true, "Request": map[string]string{"RootID": "root", "Destination": root}, "ProfileDir": profile, "RegistryDir": registry})
	write(filepath.Join(registry, "registry.json"), registryRecord{Version: 1, Entries: []registration{{profile, root}}})
	binding := Binding{RemoteRoot: "root", LocalDir: root, TokenFile: filepath.Join(dir, "token.json")}
	for _, p := range []string{"synced", "pending", "conflict", "excluded"} {
		if err := os.WriteFile(filepath.Join(root, p+".txt"), []byte("fixture"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	c := Conflict{RemoteID: "other", Path: "conflict.txt", LocalSize: 7, LocalSHA256: strings.Repeat("a", 64), RemoteVersion: "1", RemoteSize: 7, RemoteMD5: strings.Repeat("b", 32)}
	c.ID = conflictID(c)
	state := State{Version: 2, Binding: binding, PopulationComplete: true, Selection: &Selection{Mode: "all", Revision: 1, Ignore: "excluded.txt\ncache/"}, Completed: []Completed{{RemoteID: "one", Path: "synced.txt", Kind: "file", Size: 7, Version: "1", MD5: strings.Repeat("b", 32), SHA256: strings.Repeat("a", 64)}}, Conflicts: []Conflict{c}}
	path := filepath.Join(root, ".Scores")
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path, sharedMarker), nil, 0600); err != nil {
		t.Fatal(err)
	}
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	id, err := fileIdentity(info)
	if err != nil {
		t.Fatal(err)
	}
	state.DesktopLinks = true
	state.Shared = []SharedFolder{{Path: ".Scores", ShortcutID: "link", TargetID: "band", StageID: nonce(), Root: &id}}
	write(filepath.Join(profile, "state.json"), state)
	now := time.Now().UTC()
	write(filepath.Join(profile, "daemon-status.json"), map[string]any{"version": 1, "session_id": "fixture", "mode": "download", "interval": int64(time.Minute), "updated_at": now, "phase": "waiting", "outcome": "completed", "attempt_started_at": now.Add(-time.Second), "attempt_finished_at": now, "next_attempt_at": now.Add(time.Minute)})
	return profile, registry, binding
}

func TestFileIndex(t *testing.T) {
	profile, registry, binding := fileManagerFixture(t, t.TempDir())
	idx := ReadFileIndex(profile, registry, binding)
	if idx == nil {
		t.Fatal("missing index")
	}
	root := binding.LocalDir
	path := filepath.Join(root, ".Scores")
	choice := idx.Shared(path)
	if choice.Key == "" || choice.Enabled {
		t.Fatal("missing online folder")
	}
	if url, err := ShortcutURL(profile, registry, binding, choice.Key); err != nil || url != "https://drive.google.com/open?id=link" {
		t.Fatal("wrong shortcut", err)
	}
	if _, err := ShortcutURL(profile, registry, binding, "stale"); err == nil {
		t.Fatal("stale shortcut")
	}
	if err := os.Remove(filepath.Join(path, sharedMarker)); err != nil {
		t.Fatal(err)
	}
	if ReadFileIndex(profile, registry, binding).Shared(path).Key != "" {
		t.Fatal("trusted unmarked folder")
	}
	if err := os.Symlink(filepath.Join(root, "synced.txt"), filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "cache"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "cache", "tmp"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"synced.txt": "synced", "conflict.txt": "conflict", "excluded.txt": "excluded", "pending.txt": "pending", "link": "", "cache/tmp": "excluded", "missing": "", "../Files-copy": "", "": "conflict"} {
		if got := idx.Status(filepath.Join(root, name), true, time.Now()); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	synced := filepath.Join(root, "synced.txt")
	if idx.Status(synced, false, time.Now()) != "offline" || idx.Status(synced, true, time.Time{}) != "pending" {
		t.Fatal("stale sync")
	}
	finished := time.Now().Add(-time.Hour)
	old := finished.Add(-time.Hour)
	if err := os.WriteFile(synced, []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(synced, old, old); err != nil {
		t.Fatal(err)
	}
	if idx.Status(synced, true, finished) != "pending" {
		t.Fatal("missed same-size replacement with preserved mtime")
	}
	if err := os.WriteFile(synced, []byte("larger edit"), 0600); err != nil {
		t.Fatal(err)
	}
	if idx.Status(synced, true, time.Now()) != "pending" {
		t.Fatal("missed edit")
	}
	binding.RemoteRoot = "wrong"
	if ReadFileIndex(profile, registry, binding) != nil {
		t.Fatal("wrong binding")
	}
	binding.RemoteRoot = "root"
	if err := os.Remove(filepath.Join(registry, "registry.json")); err != nil {
		t.Fatal(err)
	}
	if ReadFileIndex(profile, registry, binding) != nil {
		t.Fatal("missing registry")
	}
}

func TestFileManagerGuest(t *testing.T) {
	if os.Getenv("GROVE_FILES_GUEST") != "1" || os.Getenv("HOME") != "/home/tester" {
		t.Skip("requires disposable file manager guest")
	}
	if _, err := os.Stat("/.dockerenv"); err != nil {
		t.Fatal(err)
	}
	profile, _, _ := fileManagerFixture(t, os.Getenv("HOME"))
	lease, err := privatefs.AcquireLease(filepath.Join(profile, "daemon.lock"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = lease.Close() }()
	if err = os.WriteFile("/tmp/fixture-ready", nil, 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	for ctx.Err() == nil {
		if _, err = os.Stat("/tmp/stop-fixture"); err == nil {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatal("fixture timeout")
}

func TestFileIndexInitialCheckpoint(t *testing.T) {
	opts, registry, _, path := interruptedInitial(t)
	s := testProfileState(t, opts)
	idx := ReadFileIndex(opts.ProfileDir, registry, s.Binding)
	if idx == nil || idx.ready || len(idx.completed) != 67 {
		t.Fatal("inconsistent partial file index")
	}
	if err := os.Truncate(path, 0); err != nil {
		t.Fatal(err)
	}
	if ReadFileIndex(opts.ProfileDir, registry, s.Binding) != nil {
		t.Fatal("indexed damaged history")
	}
}

func TestDirectSharedRegistration(t *testing.T) {
	s, o, a, b := browserFixture(t)
	ctx := t.Context()
	path := []string{sharedKey(a.remote.files["band"])}
	preview, err := s.PreviewShared(ctx, o.ProfileDir, b, path)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.KeepShared(ctx, o.ProfileDir, b, path, preview); err != nil {
		t.Fatal(err)
	}
	if _, err = s.RunExisting(ctx, o.ProfileDir, b, false); err != nil {
		t.Fatal(err)
	}
	key := testProfileState(t, o).Shared[0].key()
	if got, err := SharedLocalPath(o.ProfileDir, s.RegistryDir, b, key); err != nil || got != preview.Destination {
		t.Fatal("invalid folder", err)
	}
	if lease, err := registerDestination(s.RegistryDir, t.TempDir(), preview.Destination); err == nil {
		_ = lease.Close()
		t.Fatal("shared destination not protected")
	}
	lease, err := s.LockForReset(ctx, o.ProfileDir, s.RegistryDir, b, "test-reset", false)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = lease.Close() }()
	if err = lease.Retire(); err != nil {
		t.Fatal(err)
	}
	if hasRegistration(o.ProfileDir, s.RegistryDir, b.LocalDir) || hasRegistration(o.ProfileDir, s.RegistryDir, sharedDir(b)) {
		t.Fatal("leaked registration")
	}
	if _, err = os.Stat(filepath.Join(preview.Destination, "song.pdf")); err != nil {
		t.Fatal("reset deleted offline copies")
	}
}
