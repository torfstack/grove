package syncengine

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
)

func interruptSave(t *testing.T, e *executor, visible bool, target int, run func() error) State {
	t.Helper()
	failure := errors.New("interrupted state save")
	save := e.save
	calls := 0
	e.save = func() error {
		calls++
		if calls != target {
			return save()
		}
		if visible {
			if err := save(); err != nil {
				return err
			}
		}
		return failure
	}
	err := run()
	e.save = save
	if !errors.Is(err, failure) || calls != target {
		t.Fatalf("save %d, saw %d calls and %v", target, calls, err)
	}
	reopened, err := loadState(e.profileDir, e.state.Binding)
	if err != nil {
		t.Fatal(err)
	}
	return reopened
}

func TestUploadCleanupSaveBoundary(t *testing.T) {
	for _, visible := range []bool{false, true} {
		t.Run(fmt.Sprint(visible), func(t *testing.T) {
			_, o, s, e, api := recoveryFixture(t, OpCreate)
			setRecoveredHead(t, e, api, OpCreate)
			wrapped := &recoveryAPI{uploadAPI: api}
			e.api, e.mutation = wrapped, wrapped
			stage := s.Transaction.StagePath
			if err := e.root.WriteFile("a", []byte("new edit"), 0600); err != nil {
				t.Fatal(err)
			}
			reopened := interruptSave(t, e, visible, 3, func() error { return e.replay().recoverUpload(t.Context()) })
			if (reopened.Transaction == nil) != visible || len(reopened.Completed) != 1 || reopened.Completed[0].SHA256 != hashText("edit") {
				t.Fatalf("wrong commit or journal after save")
			}
			if _, err := os.Stat(filepath.Join(o.ProfileDir, stage)); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("stage remained: %v", err)
			}
			*s = reopened
			if s.Transaction != nil {
				if s.Transaction.Phase != "committed" {
					t.Fatal(s.Transaction.Phase)
				}
				if err := e.replay().recoverUpload(t.Context()); err != nil {
					t.Fatal(err)
				}
			}
			if data, err := e.root.ReadFile("a"); err != nil || string(data) != "new edit" || s.Transaction != nil {
				t.Fatalf("lost edit or failed replay: %v", err)
			}
		})
	}
}

func TestConflictSaveBoundary(t *testing.T) {
	for _, visible := range []bool{false, true} {
		for _, target := range []int{1, 2} {
			t.Run(fmt.Sprint(visible, "/", target), func(t *testing.T) {
				_, _, s, e, api := recoveryFixture(t, OpUpload)
				op := s.Transaction.Operation
				if err := e.clearJournal(); err != nil {
					t.Fatal(err)
				}
				api.file.Version, api.file.HeadRevisionID = "2", "rev-2"
				api.data = []byte("cloud")
				api.file.Size, api.file.MD5 = 5, md5Text("cloud")
				op.Entry.Remote = api.file
				c := Conflict{Path: "a", Baseline: s.Completed[0], LocalSHA256: hashText("edit"), LocalSize: 4, RemoteID: "a", RemoteVersion: "2", RemoteMD5: api.file.MD5, RemoteSize: 5}
				op.Conflict = &c
				reopened := interruptSave(t, e, visible, target, func() error {
					if err := e.conflicts().recordConflict(t.Context(), op); err != nil {
						return err
					}
					c.SelectedSide = SideCloud
					return e.conflicts().installCloudCandidate(t.Context(), c, api.file)
				})
				if len(s.Conflicts) != target-1 {
					t.Fatal("failed save changed conflict state")
				}
				committed := target - 1
				if visible {
					committed++
				}
				want := "edit"
				if target >= 2 {
					want = "cloud"
				}
				if data, err := e.root.ReadFile("a"); err != nil || string(data) != want {
					t.Fatalf("unexpected local data: %v", err)
				}
				if len(reopened.Completed) != 1 || (reopened.Completed[0].SHA256 == hashText("cloud")) != (committed >= 2) {
					t.Fatal("wrong baseline")
				}
				if committed == 1 {
					if len(reopened.Conflicts) != 1 || reopened.Conflicts[0].ID != c.ID {
						t.Fatal("lost conflict")
					}
				} else if len(reopened.Conflicts) != 0 {
					t.Fatal("unexpected conflict")
				}
				if err := verifyPrivateStage(e.profileDir, c.LocalStagePath, c.LocalStageIdentity, c.LocalSHA256, md5Text("edit"), 4); err != nil {
					t.Fatal(err)
				}
				if err := verifyPrivateStage(e.profileDir, c.CloudStagePath, c.CloudStageIdentity, c.CloudSHA256, c.CloudMD5, 5); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

func stagedConflicts(t *testing.T, profile string) []Conflict {
	t.Helper()
	var conflicts []Conflict
	for _, name := range []string{"a", "b", "c"} {
		local, lid := createConflictTestStage(t, profile, ".grove-upload-"+name, []byte("local"))
		cloud, cid := createConflictTestStage(t, profile, ".grove-cloud-conflict-"+name, []byte("cloud"))
		c := Conflict{Path: name, RemoteID: name, RemoteVersion: "1", RemoteSize: 5, RemoteMD5: md5Text("cloud"),
			LocalSize: 5, LocalSHA256: hashText("local"), LocalStagePath: local, LocalStageIdentity: &lid,
			RemoteRevisionID: "rev", CloudStagePath: cloud, CloudStageIdentity: &cid, CloudSHA256: hashText("cloud")}
		c.ID = conflictID(c)
		conflicts = append(conflicts, normalizeConflict(c))
	}
	return conflicts
}

func TestForgetConflictSaveBoundary(t *testing.T) {
	for _, idx := range []int{0, 1} {
		for _, mode := range []string{"rejected", "visible", "success"} {
			t.Run(fmt.Sprintf("%d/%s", idx, mode), func(t *testing.T) {
				dir := t.TempDir()
				s := State{Version: 3, PopulationComplete: true, Conflicts: stagedConflicts(t, dir)}
				e := executor{profileDir: dir, state: &s, save: func() error { return saveState(dir, s) }}
				if err := e.save(); err != nil {
					t.Fatal(err)
				}
				before := slices.Clone(s.Conflicts)
				removed := before[idx]
				after := append(slices.Clone(before[:idx]), before[idx+1:]...)
				run := func() error { return e.conflicts().forgetConflict(t.Context(), removed) }
				if mode == "success" {
					if err := run(); err != nil {
						t.Fatal(err)
					}
				} else {
					interruptSave(t, &e, mode == "visible", 1, run)
				}
				disk, err := loadState(dir, s.Binding)
				if err != nil {
					t.Fatal(err)
				}
				memoryWant, diskWant := before, after
				if mode == "success" {
					memoryWant = after
				}
				if mode == "rejected" {
					diskWant = before
				}
				if !reflect.DeepEqual(s.Conflicts, memoryWant) || !reflect.DeepEqual(disk.Conflicts, diskWant) {
					t.Fatal("conflict order or stage identity changed")
				}
				for i, c := range before {
					for _, path := range []string{c.LocalStagePath, c.CloudStagePath} {
						_, err := os.Stat(filepath.Join(dir, path))
						if mode == "success" && idx == i {
							if !errors.Is(err, os.ErrNotExist) {
								t.Fatal("resolved stage retained")
							}
						} else if err != nil {
							t.Fatal(err)
						}
					}
				}
			})
		}
	}
}

func TestNormalizationPreservesSnapshot(t *testing.T) {
	original := []Conflict{{CandidateSetVersion: 1, CloudCandidates: []CloudCandidate{{RevisionID: "z"}, {RevisionID: "a"}}}}
	normalized := normalizeConflicts(original)
	if normalized[0].CloudCandidates[0].RevisionID != "a" || original[0].CloudCandidates[0].RevisionID != "z" {
		t.Fatal("normalization modified previous candidates")
	}
}
