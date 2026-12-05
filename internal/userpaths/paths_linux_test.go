package userpaths

import (
	"path/filepath"
	"testing"
)

func TestLinuxHomes(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	for _, item := range []struct {
		key      string
		resolve  func() (string, error)
		fallback string
	}{
		{"XDG_CONFIG_HOME", ConfigHome, filepath.Join(home, ".config")},
		{"XDG_STATE_HOME", StateHome, filepath.Join(home, ".local", "state")},
	} {
		t.Run(item.key, func(t *testing.T) {
			for _, value := range []string{"", "relative", filepath.Join(home, "with spaces")} {
				t.Setenv(item.key, value)
				want := item.fallback
				if filepath.IsAbs(value) {
					want = value
				}
				got, err := item.resolve()
				if err != nil || got != want {
					t.Fatalf("home for %q = %q, %v; want %q", value, got, err, want)
				}
			}
		})
	}
}
