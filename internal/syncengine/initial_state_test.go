package syncengine

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/torfstack/grove/internal/drive"
	"github.com/torfstack/grove/internal/privatefs"
)

type stopInitial struct{ *benchmarkDrive }

func (d stopInitial) Download(ctx context.Context, id string, w io.Writer) error {
	if d.downloads == 67 {
		return errors.New("stop initial sync")
	}
	return d.benchmarkDrive.Download(ctx, id, w)
}

func interruptedInitial(t *testing.T) (Options, string, *benchmarkDrive, string) {
	t.Helper()
	opts, registry := options(t)
	d := newBenchmarkDrive(false)
	if _, err := testRun(t.Context(), opts, stopInitial{d}, registry); err == nil || d.downloads != 67 {
		t.Fatalf("expected interruption after 67 entries: %d %v", d.downloads, err)
	}
	paths, err := filepath.Glob(filepath.Join(opts.ProfileDir, ".grove-initial-*"))
	if err != nil || len(paths) != 1 {
		t.Fatal("missing initial history")
	}
	return opts, registry, d, paths[0]
}

func TestInitialStateResume(t *testing.T) {
	opts, registry, d, path := interruptedInitial(t)
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(f, `[{"partial":`); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	s := testProfileState(t, opts)
	if len(s.Completed) != 67 || s.Pending == nil || s.Pending.Phase != "downloading" {
		t.Fatal("lost recovery state")
	}
	summary, err := (Service{}).InspectProfile(t.Context(), opts.ProfileDir)
	if err != nil || !summary.RecoveryPending || summary.RecoveryPath != s.Pending.Entry.Path {
		t.Fatalf("profile inspection: %v", err)
	}
	result, err := testRun(t.Context(), opts, d, registry)
	if err != nil || result.Skipped != 67 || d.downloads != benchmarkFiles {
		t.Fatalf("resume: %+v %v", result, err)
	}
	s = testProfileState(t, opts)
	if !s.PopulationComplete || len(s.Completed) != benchmarkFiles || s.Pending != nil {
		t.Fatal("incomplete final state")
	}
	paths, err := filepath.Glob(filepath.Join(opts.ProfileDir, ".grove-initial-*"))
	if err != nil || len(paths) != 0 {
		t.Fatal("history retained after compaction")
	}
}

func TestInitialStateCorruption(t *testing.T) {
	for _, mode := range []string{"missing", "truncated", "modified", "symlink", "wrong count", "wrong version"} {
		t.Run(mode, func(t *testing.T) {
			opts, registry, _, path := interruptedInitial(t)
			corruptCheckpoint(t, mode, path, opts.ProfileDir)
			service := Service{RegistryDir: registry, OpenAPI: func(context.Context, string, string) (drive.API, func() error, error) {
				t.Fatal("opened Drive with invalid history")
				return nil, nil, errors.New("unexpected open")
			}}
			if _, err := service.Run(t.Context(), opts); err == nil {
				t.Fatal("accepted invalid history")
			}
			if _, err := service.InspectProfile(t.Context(), opts.ProfileDir); err == nil {
				t.Fatal("inspection accepted invalid history")
			}
		})
	}
}

func corruptCheckpoint(t *testing.T, mode, path, profile string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	switch mode {
	case "wrong count", "wrong version":
		var rec stateRecord
		statePath := filepath.Join(profile, "state.json")
		if err := privatefs.ReadJSON(statePath, &rec); err != nil {
			t.Fatal(err)
		}
		if mode == "wrong count" {
			rec.Prefix.Count++
		} else {
			rec.Prefix.Version = 5 - rec.Prefix.Version
		}
		err = privatefs.WriteCompactJSON(statePath, rec)
	case "missing":
		err = os.Remove(path)
	case "truncated":
		err = os.Truncate(path, int64(len(data)-1))
	case "modified":
		i := bytes.LastIndex(data, []byte("item-"))
		if i < 0 {
			t.Fatal("missing history entries")
		}
		data[i] = 'X'
		err = os.WriteFile(path, data, 0600)
	case "symlink":
		if err = os.Rename(path, path+".original"); err == nil {
			err = os.Symlink(path+".original", path)
		}
	}
	if err != nil {
		t.Fatal(err)
	}
}

func folderHistory(count int) State {
	s := State{Version: 2}
	for i := range count {
		name := fmt.Sprintf("folder-%04d", i)
		s.Completed = append(s.Completed, Completed{Kind: "folder", Path: name, RemoteID: name})
	}
	return s
}

func TestInitialStateFailedAppend(t *testing.T) {
	profile := t.TempDir()
	w := initialWriter{profile: profile}
	if err := w.save(folderHistory(initialBlock)); err != nil {
		t.Fatal(err)
	}
	if err := w.file.Close(); err != nil {
		t.Fatal(err)
	}
	if err := w.save(folderHistory(2 * initialBlock)); err == nil {
		t.Fatal("failed append committed")
	}
	state, err := loadState(profile, Binding{})
	if err != nil || len(state.Completed) != initialBlock {
		t.Fatalf("lost previous checkpoint: %v", err)
	}
}

func TestInitialStatePlan(t *testing.T) {
	if !appendOnlyInitial(State{}, Plan{Operations: []Operation{{Kind: OpSkip}, {Kind: OpMkdir}, {Kind: OpDownload}}}) {
		t.Fatal("append-only plan rejected")
	}
	for _, op := range []Operation{{Kind: OpMove}, {Kind: OpRecord}, {Kind: OpReplace}, {Kind: OpDownload, Before: []Completed{{}}}, {Kind: OpTrash}, {Kind: OpConflict}} {
		if appendOnlyInitial(State{}, Plan{Operations: []Operation{op}}) {
			t.Fatalf("accepted non-append operation %v", op.Kind)
		}
	}
	if appendOnlyInitial(State{PopulationComplete: true}, Plan{}) {
		t.Fatal("accepted populated state")
	}
}

func TestInitialProbeRecovery(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	profile := t.TempDir()
	w := initialWriter{profile: profile}
	defer w.close()
	s := State{Version: 2, probeChanges: map[string]FileIdentity{}}
	var snapshot Snapshot
	for i := range 130 {
		snapshot.Entries = append(snapshot.Entries, Entry{Path: fmt.Sprintf("file-%03d", i)})
	}
	var foreign string
	link := func(source, target string) error {
		switch filepath.Base(target) {
		case "file-065":
			return os.ErrPermission
		case "file-129":
			foreign = target
			if err := root.WriteFile(target, nil, 0600); err != nil {
				t.Fatal(err)
			}
		}
		return root.Link(source, target)
	}
	if err := probeDestinationWithLink(root, snapshot, &s, func() error { return w.save(s) }, link); err == nil || foreign == "" {
		t.Fatal("did not stop at unowned file")
	}
	w.close()
	saved, err := loadState(profile, Binding{})
	if err != nil {
		t.Fatal(err)
	}
	if len(saved.ProbeEntries) != 132 || len(saved.ProbeIdentities) != 131 {
		t.Fatal("incomplete probe journal")
	}
	if saved.ProbeIdentities[foreign] != saved.ProbeIdentities[filepath.Join(saved.ProbePath, "file-128")] {
		t.Fatal("missing link intent")
	}
	save := func() error { return saveState(profile, saved) }
	if err := clearProbe(root, &saved, save); err == nil {
		t.Fatal("accepted unowned probe")
	}
	if err := root.Remove(foreign); err != nil {
		t.Fatal("unowned file was lost")
	}
	if err := clearProbe(root, &saved, save); err != nil {
		t.Fatalf("cannot recover fallback identity: %v", err)
	}
	if _, err := root.Lstat(s.ProbePath); !os.IsNotExist(err) {
		t.Fatal("probe remains")
	}
}
