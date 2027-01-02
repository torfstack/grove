package syncengine

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/torfstack/grove/internal/drive"
)

func TestMacDestinationAliases(t *testing.T) {
	for _, pair := range []struct{ name, first, second string }{
		{"case", "Report", "report"},
		{"unicode", "caf\u00e9", "cafe\u0301"},
	} {
		for _, kind := range []string{"file", "folder", "mixed"} {
			t.Run(pair.name+"/"+kind, func(t *testing.T) {
				dir := t.TempDir()
				first := filepath.Join(dir, pair.first)
				if err := os.WriteFile(first, []byte("existing"), 0600); err != nil {
					t.Fatal(err)
				}
				_, err := os.Stat(filepath.Join(dir, pair.second))
				if errors.Is(err, os.ErrNotExist) {
					t.Skip("volume treats these names as distinct")
				}
				if err != nil {
					t.Fatal(err)
				}
				root, err := os.OpenRoot(dir)
				if err != nil {
					t.Fatal(err)
				}
				defer func() {
					if err := root.Close(); err != nil {
						t.Error(err)
					}
				}()
				var snapshot Snapshot
				for _, name := range []string{pair.first, pair.second} {
					remote := file(name, name)
					if kind == "folder" || kind == "mixed" && name == pair.first {
						remote.MIMEType = drive.FolderMIME
					}
					snapshot.Entries = append(snapshot.Entries, Entry{Path: name, Remote: remote})
				}
				if kind == "file" && pair.name == "case" {
					// Put the alias in a second group with a different hard-link identity.
					for i := range 64 {
						snapshot.Entries = append(snapshot.Entries, Entry{Path: fmt.Sprintf("extra-%02d", i)})
					}
				}
				state := State{}
				err = probeDestination(root, snapshot, &state, func() error { return nil })
				if err == nil || !strings.Contains(err.Error(), "incompatible names") {
					t.Fatalf("expected collision, got %v", err)
				}
				if state.ProbePath != "" || len(state.ProbeEntries) != 0 || len(state.ProbeIdentities) != 0 {
					t.Fatal("collision left pending validation")
				}
				snapshot.Entries[1].Path = "renamed"
				snapshot.Entries[1].Remote.Name = "renamed"
				if err := probeDestination(root, snapshot, &state, func() error { return nil }); err != nil {
					t.Fatal("retry after renaming failed", err)
				}
				entries, err := os.ReadDir(dir)
				if err != nil || len(entries) != 1 || state.ProbePath != "" || len(state.ProbeEntries) != 0 {
					t.Fatal("probe did not clean up", err)
				}
				if data, err := os.ReadFile(first); err != nil || string(data) != "existing" {
					t.Fatal("changed user file", err)
				}
			})
		}
	}
}
