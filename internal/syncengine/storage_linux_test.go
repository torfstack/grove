package syncengine

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/torfstack/grove/internal/drive"
)

type fullDiskDownload struct{ *downloadAPI }

func (d fullDiskDownload) Download(_ context.Context, _ string, w io.Writer) error {
	if _, err := w.Write(d.data[:4]); err != nil {
		return err
	}
	return syscall.ENOSPC
}

func TestDiskFullMidDownload(t *testing.T) {
	opts, registry := options(t)
	api := downloader()
	if _, err := testRun(t.Context(), opts, fullDiskDownload{api}, registry); !errors.Is(err, syscall.ENOSPC) {
		t.Fatalf("expected disk full: %v", err)
	}
	p := testProfileState(t, opts).Pending
	if p == nil || p.Phase != "downloading" || p.TempIdentity == nil {
		t.Fatal("missing durable download identity")
	}
	if _, err := os.Stat(filepath.Join(opts.LocalDir, p.Entry.Path)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("partial download published")
	}
	if _, err := testRun(t.Context(), opts, api, registry); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(filepath.Join(opts.LocalDir, p.Entry.Path)); err != nil || !bytes.Equal(data, api.data) {
		t.Fatal("retry did not converge")
	}
	if _, err := os.Stat(filepath.Join(opts.LocalDir, p.TempPath)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("partial stage remains")
	}
}

func TestCorruptProfilePreservesEdits(t *testing.T) {
	opts, registry := options(t)
	api := downloader()
	if _, err := testRun(t.Context(), opts, api, registry); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(opts.ProfileDir, "state.json")
	good, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	local := filepath.Join(opts.LocalDir, "file.txt")
	if err := os.WriteFile(local, []byte("my edit"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, bad := range [][]byte{good[:len(good)/2], append(bytes.Clone(good), '!'), []byte("{}")} {
		if err := os.WriteFile(path, bad, 0600); err != nil {
			t.Fatal(err)
		}
		opened := false
		service := Service{RegistryDir: registry, OpenAPI: func(context.Context, string, string) (drive.API, func() error, error) {
			opened = true
			return nil, nil, errors.New("unexpected provider access")
		}}
		if _, err := service.Run(t.Context(), opts); err == nil || opened {
			t.Fatal("corrupt state reached provider")
		}
		if data, err := os.ReadFile(path); err != nil || !bytes.Equal(data, bad) {
			t.Fatal("damaged state replaced")
		}
		if data, err := os.ReadFile(local); err != nil || string(data) != "my edit" {
			t.Fatal("user edit lost")
		}
	}
}

func TestPublicationCrash(t *testing.T) {
	if phase := os.Getenv("GROVE_TEST_CRASH_PHASE"); phase != "" {
		if err := os.Mkdir("destination", 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.Mkdir("profile", 0700); err != nil {
			t.Fatal(err)
		}
		root, err := os.OpenRoot("destination")
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = root.Close() }()
		api := downloader()
		ex := executor{root: root, api: api, state: &State{Version: 2}, downloadSession: downloadSession{anonymous: os.Getenv("GROVE_TEST_ANONYMOUS") == "1"}}
		ex.save = func() error {
			p := ex.state.Pending
			if p == nil && phase == "after" {
				os.Exit(73)
			}
			if err := saveState("profile", *ex.state); err != nil {
				return err
			}
			if p != nil && p.Phase == "verified" && phase == "before" {
				os.Exit(73)
			}
			return nil
		}
		t.Fatal(ex.execute(t.Context(), Operation{Kind: OpDownload, Entry: Entry{Path: "file.txt", Remote: api.children[0]}}))
	}
	for _, tc := range []struct{ mode, phase string }{
		{"named", "before"}, {"named", "after"}, {"anonymous", "before"}, {"anonymous", "after"},
	} {
		mode, phase := tc.mode, tc.phase
		t.Run(mode+"/"+phase, func(t *testing.T) {
			dir := t.TempDir()
			dest := filepath.Join(dir, "destination")
			exe, err := os.Executable()
			if err != nil {
				t.Fatal(err)
			}
			cmd := exec.CommandContext(t.Context(), exe, "-test.run=^TestPublicationCrash$")
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "GROVE_TEST_CRASH_PHASE="+phase)
			if mode == "anonymous" {
				requireAnonymous(t, dir)
				cmd.Env = append(cmd.Env, "GROVE_TEST_ANONYMOUS=1")
			}
			out, err := cmd.CombinedOutput()
			if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != 73 {
				t.Fatalf("crash point missed: %v %s", err, out)
			}
			profile := filepath.Join(dir, "profile")
			state, err := loadState(profile, Binding{})
			if err != nil || state.Pending == nil || state.Pending.Phase != "verified" {
				t.Fatalf("missing verified intent: %v", err)
			}
			if mode == "anonymous" && (state.Pending.TempPath != "" || state.Pending.TempIdentity == nil) {
				t.Fatal("missing anonymous identity")
			}
			if mode == "anonymous" && phase == "before" {
				if files, err := os.ReadDir(dest); err != nil || len(files) != 0 {
					t.Fatal("anonymous stage survived exit")
				}
			}
			root, err := os.OpenRoot(dest)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = root.Close() }()
			api := downloader()
			entry := Entry{Path: "file.txt", Remote: api.children[0]}
			ex := executor{root: root, api: api, state: &state, save: func() error { return saveState(profile, state) }}
			snap := Snapshot{Entries: []Entry{entry}}
			if phase == "after" {
				if data, err := root.ReadFile(entry.Path); err != nil || !bytes.Equal(data, api.data) {
					t.Fatal("missing published file")
				}
				if err := root.WriteFile(entry.Path, bytes.Repeat([]byte("x"), len(api.data)), 0600); err != nil {
					t.Fatal(err)
				}
				if err := ex.recover(t.Context(), snap); err == nil {
					t.Fatal("accepted conflicting edit")
				}
				if data, err := root.ReadFile(entry.Path); err != nil || !bytes.Equal(data, bytes.Repeat([]byte("x"), len(api.data))) {
					t.Fatal("recovery altered edit")
				}
				if err := root.WriteFile(entry.Path, api.data, 0600); err != nil {
					t.Fatal(err)
				}
			}
			if err := ex.recover(t.Context(), snap); err != nil {
				t.Fatal(err)
			}
			if phase == "before" {
				if err := ex.execute(t.Context(), Operation{Kind: OpDownload, Entry: entry}); err != nil {
					t.Fatal(err)
				}
			} else if api.downloads != 0 {
				t.Fatal("redownloaded published file")
			}
			saved, err := loadState(profile, Binding{})
			if err != nil || saved.Pending != nil || len(saved.Completed) != 1 {
				t.Fatalf("incomplete recovery: %v", err)
			}
			if data, err := root.ReadFile(entry.Path); err != nil || !bytes.Equal(data, api.data) {
				t.Fatal("wrong recovered bytes")
			}
		})
	}
}

func TestInitialStateCrash(t *testing.T) {
	if phase := os.Getenv("GROVE_TEST_INITIAL_COMMIT"); phase != "" {
		if err := os.Mkdir("profile", 0700); err != nil {
			t.Fatal(err)
		}
		w := initialWriter{profile: "profile"}
		if err := w.save(folderHistory(initialBlock)); err != nil {
			t.Fatal(err)
		}
		next := folderHistory(2 * initialBlock)
		if err := w.appendChanges(next); err != nil {
			t.Fatal(err)
		}
		if phase == "published" {
			if err := w.save(next); err != nil {
				t.Fatal(err)
			}
		}
		os.Exit(73)
	}
	for phase, want := range map[string]int{"appended": initialBlock, "published": 2 * initialBlock} {
		t.Run(phase, func(t *testing.T) {
			exe, err := os.Executable()
			if err != nil {
				t.Fatal(err)
			}
			cmd := exec.CommandContext(t.Context(), exe, "-test.run=^TestInitialStateCrash$")
			cmd.Dir = t.TempDir()
			cmd.Env = append(os.Environ(), "GROVE_TEST_INITIAL_COMMIT="+phase)
			output, err := cmd.CombinedOutput()
			if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != 73 {
				t.Fatalf("crash point missed: %v %s", err, output)
			}
			profile := filepath.Join(cmd.Dir, "profile")
			s, err := loadState(profile, Binding{})
			if err != nil || len(s.Completed) != want {
				t.Fatalf("recovered %d, want %d: %v", len(s.Completed), want, err)
			}
			s.PopulationComplete = true
			if err := saveState(profile, s); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(s.source.path); !errors.Is(err, os.ErrNotExist) {
				t.Fatal("obsolete history was not removed")
			}
		})
	}
}
