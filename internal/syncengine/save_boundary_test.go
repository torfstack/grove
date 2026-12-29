package syncengine

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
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
			reopened := interruptSave(t, e, visible, 3, func() error { return e.recoverUpload(t.Context()) })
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
				if err := e.recoverUpload(t.Context()); err != nil {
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
					if err := e.recordConflict(t.Context(), op); err != nil {
						return err
					}
					c.SelectedSide = SideCloud
					return e.installCloudCandidate(t.Context(), c, api.file)
				})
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
