package desktop

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/torfstack/grove/internal/privatefs"
)

func TestMacDestinationReview(t *testing.T) {
	s, m, req := macFixture(t)
	t.Setenv("XDG_STATE_HOME", filepath.Join(filepath.Dir(req.Destination), "CLI"))
	dir := req.Destination
	child := filepath.Join(dir, "empty")
	if err := os.MkdirAll(child, 0700); err != nil {
		t.Fatal(err)
	}
	link := dir + "-link"
	if err := os.Symlink(child, link); err != nil {
		t.Fatal(err)
	}
	for _, invalid := range []string{"relative", dir, link, m.root, m.binary, dir + "-missing"} {
		if _, err := s.ReviewDestination(invalid); err == nil {
			t.Errorf("accepted invalid destination %q", invalid)
		}
	}
	if got, err := s.ReviewDestination(child); err != nil || got != child {
		t.Fatalf("empty folder: %v", err)
	}
	for _, path := range []string{s.dir, m.config, m.plist, m.login, s.engine.RegistryDir} {
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			t.Fatal("review changed account or registered a profile")
		}
	}
	if err := os.Chmod(child, 0500); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReviewDestination(child); err == nil {
		t.Fatal("accepted unwritable folder")
	}
	if err := os.Chmod(child, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0500); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReviewDestination(child); err == nil {
		t.Error("accepted destination without permission to reserve it")
	}
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	for _, registry := range []string{filepath.Join(os.Getenv("XDG_STATE_HOME"), "grove", "destinations"), s.engine.RegistryDir} {
		path := filepath.Join(registry, "registry.json")
		if err := privatefs.WriteJSON(path, map[string]any{"version": 1, "entries": []map[string]string{{"profile": m.root, "destination": dir}}}); err != nil {
			t.Fatal(err)
		}
		if _, err := s.ReviewDestination(child); err == nil {
			t.Fatal("accepted registered ancestor")
		}
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
	}
}
