package syncengine

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func combinedFixture(t *testing.T, dir string) (*executor, []Operation) {
	t.Helper()
	local, profile := filepath.Join(dir, "local"), filepath.Join(dir, "profile")
	for _, path := range []string{local, profile} {
		if err := os.Mkdir(path, 0700); err != nil {
			t.Fatal(err)
		}
	}
	root, err := os.OpenRoot(local)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = root.Close() })
	state := folderHistory(initialBlock - 1)
	w := &initialWriter{profile: profile}
	t.Cleanup(w.close)
	q := &mediaQueue{ctx: t.Context(), window: 2, pending: map[string]*mediaBuffer{}}
	e := &executor{root: root, state: &state, downloadSession: downloadSession{anonymous: true, reads: q}, profileDir: profile, save: func() error { return w.save(state) }}
	var ops []Operation
	for _, id := range []string{"a", "b"} {
		f := file(id, id)
		ops = append(ops, Operation{Kind: OpDownload, Entry: Entry{Path: id, Remote: f}})
		b := &mediaBuffer{fresh: f, ready: make(chan struct{}), observed: time.Now(), refreshed: true}
		close(b.ready)
		q.pending[id] = b
	}
	return e, ops
}

func TestCombinedPublicationCrash(t *testing.T) {
	if phase := os.Getenv("GROVE_TEST_COMBINED_CRASH"); phase != "" {
		e, ops := combinedFixture(t, ".")
		if err := e.executeNext(t.Context(), nil, ops); err != nil || !e.completionDue {
			t.Fatalf("first publication: %v", err)
		}
		if phase == "before" {
			os.Exit(73)
		}
		save := e.save
		e.save = func() error {
			if err := save(); err != nil {
				return err
			}
			os.Exit(73)
			return nil
		}
		t.Fatal(e.executeNext(t.Context(), nil, ops[1:]))
	}
	for _, phase := range []string{"before", "after"} {
		t.Run(phase, func(t *testing.T) {
			dir := t.TempDir()
			requireAnonymous(t, dir)
			exe, err := os.Executable()
			if err != nil {
				t.Fatal(err)
			}
			cmd := exec.CommandContext(t.Context(), exe, "-test.run=^TestCombinedPublicationCrash$")
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "GROVE_TEST_COMBINED_CRASH="+phase)
			out, err := cmd.CombinedOutput()
			if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != 73 {
				t.Fatalf("missed crash: %v %s", err, out)
			}
			profile := filepath.Join(dir, "profile")
			state, err := loadState(profile, Binding{})
			count, id := initialBlock-1, "a"
			if phase == "after" {
				count, id = initialBlock, "b"
			}
			if err != nil || len(state.Completed) != count || state.Pending == nil || state.Pending.Entry.Path != id || state.Pending.Phase != "verified" {
				t.Fatalf("invalid checkpoint: %v", err)
			}
			root, err := os.OpenRoot(filepath.Join(dir, "local"))
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = root.Close() }()
			e := executor{root: root, state: &state, save: func() error { return saveState(profile, state) }}
			snap := Snapshot{Entries: []Entry{{Path: "a", Remote: file("a", "a")}, {Path: "b", Remote: file("b", "b")}}}
			if err = e.recover(t.Context(), snap); err != nil {
				t.Fatal(err)
			}
			saved, err := loadState(profile, Binding{})
			if err != nil || saved.Pending != nil || len(saved.Completed) != initialBlock || saved.Completed[initialBlock-1].Path != "a" {
				t.Fatalf("failed recovery: %v", err)
			}
			if _, err = root.Stat("a"); err != nil {
				t.Fatal(err)
			}
			if _, err = root.Stat("b"); !errors.Is(err, os.ErrNotExist) {
				t.Fatal("second file appeared")
			}
		})
	}
}

func TestCombinedCompletion(t *testing.T) {
	for _, scenario := range []string{"success", "cancel", "checksum", "save", "ambiguous", "expired", "stale", "blocked"} {
		t.Run(scenario, func(t *testing.T) {
			dir := t.TempDir()
			requireAnonymous(t, dir)
			e, ops := combinedFixture(t, dir)
			b := e.reads.pending["b"]
			if scenario == "stale" {
				b.observed = time.Now().Add(-maxVerificationWait)
			}
			if scenario == "blocked" {
				b.ready = make(chan struct{})
			}
			saves := 0
			save := e.save
			e.save = func() error {
				saves++
				if (scenario == "save" || scenario == "expired") && saves == 2 {
					return unix.ENOSPC
				}
				err := save()
				if scenario == "ambiguous" && saves == 2 && err == nil {
					return unix.EIO
				}
				return err
			}
			if err := e.executeNext(t.Context(), nil, ops); err != nil {
				t.Fatal(err)
			}
			if scenario == "stale" || scenario == "blocked" {
				if e.completionDue || saves != 2 {
					t.Fatal("deferred across stalled read")
				}
				return
			}
			if saves != 1 || !e.completionDue {
				t.Fatal("expected combined save")
			}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			var want error
			switch scenario {
			case "cancel":
				cancel()
				want = context.Canceled
			case "checksum":
				b.data = []byte("unexpected")
				want = errDownloadMismatch
			case "save":
				want = unix.ENOSPC
			case "ambiguous":
				want = unix.EIO
			case "expired":
				b.observed = time.Now().Add(-maxVerificationWait)
				want = unix.ENOSPC
			}
			if err := e.executeNext(ctx, nil, ops[1:]); !errors.Is(err, want) {
				t.Fatalf("got %v, want %v", err, want)
			}
			state, err := loadState(e.profileDir, Binding{})
			if err != nil || e.completionDue {
				t.Fatalf("invalid final state: %v", err)
			}
			if scenario == "ambiguous" {
				if saves != 2 || len(state.Completed) != initialBlock || state.Pending == nil || state.Pending.Entry.Path != "b" {
					t.Fatal("ambiguous save was overwritten")
				}
				return
			}
			if scenario == "save" || scenario == "expired" {
				if saves != 2 || state.Pending == nil || state.Pending.Entry.Path != "a" {
					t.Fatal("failed commit retried or lost prior record")
				}
				return
			}
			count, total := initialBlock, 2
			if want == nil {
				count++
				total++
			}
			if saves != total || len(state.Completed) != count || state.Pending != nil {
				t.Fatalf("saves %d, completed %d", saves, len(state.Completed))
			}
		})
	}
}

func TestNamedDownloadSaveBoundary(t *testing.T) {
	for _, visible := range []bool{false, true} {
		for _, target := range []int{1, 3, 4} {
			t.Run(fmt.Sprintf("%t/%d", visible, target), func(t *testing.T) {
				e, ops := combinedFixture(t, t.TempDir())
				e.anonymous = false
				if err := e.save(); err != nil {
					t.Fatal(err)
				}
				reopened := interruptSave(t, e, visible, target, func() error { return e.downloads().populate(t.Context(), ops[0]) })
				if target == 1 && e.state.Pending != nil || target == 3 && e.state.Pending.Phase != "downloading" {
					t.Fatal("failed save changed pending phase")
				}
				committed := target - 1
				if visible {
					committed++
				}
				phase := []string{"", "intent", "downloading", "verified", ""}[committed]
				if phase == "" {
					if reopened.Pending != nil {
						t.Fatal("unexpected pending record")
					}
				} else if reopened.Pending == nil || reopened.Pending.Phase != phase {
					t.Fatalf("expected %s", phase)
				}
				if (len(reopened.Completed) == initialBlock) != (committed == 4) {
					t.Fatal("wrong completed count")
				}
				if _, err := e.root.Stat("a"); target == 4 && err != nil || target != 4 && !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("incorrect publication: %v", err)
				}
			})
		}
	}
}

func TestDeferredFlushSaveBoundary(t *testing.T) {
	for _, visible := range []bool{false, true} {
		t.Run(fmt.Sprint(visible), func(t *testing.T) {
			dir := t.TempDir()
			requireAnonymous(t, dir)
			e, ops := combinedFixture(t, dir)
			if err := e.executeNext(t.Context(), nil, ops); err != nil || !e.completionDue {
				t.Fatalf("missing deferred save: %v", err)
			}
			e.reads.pending["b"].observed = time.Now().Add(-maxVerificationWait)
			reopened := interruptSave(t, e, visible, 1, func() error { return e.executeNext(t.Context(), nil, ops[1:]) })
			if e.completionDue || (reopened.Pending == nil) != visible || (len(reopened.Completed) == initialBlock) != visible {
				t.Fatal("incorrect deferred completion")
			}
			if !visible && reopened.Pending.Entry.Path != "a" {
				t.Fatal("lost prior pending file")
			}
			if _, err := e.root.Stat("b"); !errors.Is(err, os.ErrNotExist) {
				t.Fatal("published successor after failed flush")
			}
		})
	}
}

func TestPendingRecoverySaveBoundary(t *testing.T) {
	for _, visible := range []bool{false, true} {
		t.Run(fmt.Sprint(visible), func(t *testing.T) {
			e, ops := combinedFixture(t, t.TempDir())
			entry := ops[0].Entry
			pending := &Pending{Entry: entry, Phase: "intent", TempPath: ".grove-download-temp"}
			e.state.Pending = pending
			if err := e.save(); err != nil {
				t.Fatal(err)
			}
			reopened := interruptSave(t, e, visible, 1, func() error { return e.recover(t.Context(), Snapshot{Entries: []Entry{entry}}) })
			if e.state.Pending != pending || (reopened.Pending == nil) != visible {
				t.Fatal("lost prior pending record")
			}
		})
	}
}
