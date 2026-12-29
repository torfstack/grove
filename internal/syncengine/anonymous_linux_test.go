package syncengine

import (
	"context"
	"errors"
	"os"
	"testing"

	"golang.org/x/sys/unix"
)

func requireAnonymous(t *testing.T, dir string) {
	t.Helper()
	fd, err := unix.Open(dir, unix.O_TMPFILE|unix.O_WRONLY|unix.O_CLOEXEC, 0600)
	if err == nil {
		defer func() { _ = unix.Close(fd) }()
		err = unix.Linkat(fd, "", unix.AT_FDCWD, dir+"/probe", unix.AT_EMPTY_PATH)
		if err == nil {
			if err = os.Remove(dir + "/probe"); err != nil {
				t.Fatal(err)
			}
			return
		}
	}
	if unsupportedAnonymous(err) || errors.Is(err, unix.EISDIR) || errors.Is(err, unix.ENOENT) {
		t.Skipf("anonymous staging unavailable: %v", err)
	}
	t.Fatal(err)
}

func TestAnonymousDownload(t *testing.T) {
	for _, scenario := range []string{"success", "full", "save", "collision", "unsupported", "cancel", "replaced"} {
		t.Run(scenario, func(t *testing.T) {
			dir := t.TempDir()
			requireAnonymous(t, dir)
			root, err := os.OpenRoot(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = root.Close() }()
			api := downloader()
			entry := Entry{Path: "file.txt", Remote: api.children[0]}
			op := Operation{Kind: OpDownload, Entry: entry}
			ex := executor{root: root, state: &State{Version: 2}, api: api, downloadSession: downloadSession{anonymous: true}}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			saves := 0
			ex.save = func() error {
				saves++
				if ex.state.Pending != nil {
					if ex.state.Pending.Phase != "verified" || ex.state.Pending.TempPath != "" || ex.state.Pending.TempIdentity == nil {
						t.Fatal("unexpected pending state")
					}
					switch scenario {
					case "save":
						return unix.ENOSPC
					case "collision":
						return root.WriteFile(entry.Path, api.data, 0600)
					case "cancel":
						cancel()
					}
				} else if scenario == "replaced" {
					return unix.ENOSPC
				}
				return nil
			}
			if scenario == "full" {
				ex.api = fullDiskDownload{api}
			}
			if scenario == "unsupported" {
				handled, err := ex.downloads().stageAnonymous(ctx, entry, func(int, string, int, string, int) error { return unix.EPERM })
				if handled || err != nil || ex.state.Pending != nil || saves != 2 {
					t.Fatalf("fallback: %v %v", handled, err)
				}
				ex.anonymous = false
				ex.save = func() error { return nil }
			}
			err = ex.execute(ctx, op)
			switch scenario {
			case "success", "unsupported":
				if err != nil || len(ex.state.Completed) != 1 || ex.state.Pending != nil || saves != 2 {
					t.Fatalf("completion: %d saves, %v", saves, err)
				}
			case "collision", "replaced":
				if err == nil || ex.state.Pending == nil {
					t.Fatal("lost verified state")
				}
				if scenario == "replaced" {
					if err = root.Rename(entry.Path, "original"); err != nil {
						t.Fatal(err)
					}
					if err = root.WriteFile(entry.Path, api.data, 0600); err != nil {
						t.Fatal(err)
					}
				}
				ex.save = func() error { return nil }
				if err = ex.recover(ctx, Snapshot{Entries: []Entry{entry}}); err == nil {
					t.Fatal("adopted foreign file")
				}
			default:
				want := error(unix.ENOSPC)
				if scenario == "cancel" {
					want = context.Canceled
				}
				if !errors.Is(err, want) {
					t.Fatalf("expected %v, got %v", want, err)
				}
				if files, err := os.ReadDir(dir); err != nil || len(files) != 0 {
					t.Fatal("stage leaked")
				}
				return
			}
			data, err := root.ReadFile(entry.Path)
			if err != nil || string(data) != string(api.data) {
				t.Fatal("unexpected destination bytes")
			}
		})
	}
}
