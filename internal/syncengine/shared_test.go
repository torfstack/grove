package syncengine

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/torfstack/grove/internal/drive"
)

func sharedFixture(t *testing.T) (Service, Options, *remoteHTTP, Binding, ShortcutChoice) {
	t.Helper()
	s, o, r := httpService(t)
	s.SkipUnsupportedDownloads = true
	r.files["link"] = drive.File{ID: "link", Name: "Scores", Parents: []string{"root"}, OwnedByMe: true, MIMEType: drive.ShortcutMIME, TargetID: "band", TargetMIME: drive.FolderMIME}
	r.files["band"] = drive.File{ID: "band", MIMEType: drive.FolderMIME}
	r.files["set"] = drive.File{ID: "set", Name: "Set", Parents: []string{"band"}, MIMEType: drive.FolderMIME}
	r.put("song", "song.pdf", "set", "notes")
	f := r.files["song"]
	f.OwnedByMe = false
	r.files["song"] = f
	ctx := context.Background()
	if _, err := s.Run(ctx, o); err != nil {
		t.Fatal(err)
	}
	state := testProfileState(t, o)
	if len(state.SkippedFiles) != 1 || r.downloads != 2 {
		t.Fatal("shortcut followed without consent")
	}
	choices, err := s.Shortcuts(ctx, o.ProfileDir, state.Binding)
	if err != nil || len(choices) != 1 || choices[0].Path != "Scores" || choices[0].Enabled {
		t.Fatalf("choices %+v, %v", choices, err)
	}
	return s, o, r, state.Binding, choices[0]
}

func TestSharedShortcutDownloadOnly(t *testing.T) {
	s, o, r, b, c := sharedFixture(t)
	ctx := context.Background()
	if err := s.SetShortcut(ctx, o.ProfileDir, b, c.Key, true); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(o.LocalDir, "Scores", "Set", "song.pdf")
	check := func(twoWay bool, want string, warnings int) {
		t.Helper()
		if _, err := s.RunExisting(ctx, o.ProfileDir, b, twoWay); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(path)
		if err != nil || string(got) != want || r.mutations != 0 {
			t.Fatalf("got %q, err=%v, writes=%d", got, err, r.mutations)
		}
		if state := testProfileState(t, o); len(state.SkippedFiles) != warnings {
			t.Fatalf("warnings %+v", state.SkippedFiles)
		}
	}
	check(false, "notes", 0)
	r.put("song", "song.pdf", "set", "new notes")
	f := r.files["song"]
	f.OwnedByMe = false
	f.Version = "2"
	r.files["song"] = f
	check(true, "new notes", 0)
	if err := os.WriteFile(path, []byte("my edits"), 0600); err != nil {
		t.Fatal(err)
	}
	r.put("new", "other.pdf", "band", "second")
	check(true, "my edits", 1)
	if _, err := os.Stat(filepath.Join(o.LocalDir, "Scores", "other.pdf")); err != nil {
		t.Fatal(err)
	}
	delete(r.files, "band")
	check(true, "my edits", 1)
	if err := s.SetShortcut(ctx, o.ProfileDir, b, c.Key, false); err != nil {
		t.Fatal(err)
	}
	delete(r.files, "link")
	check(true, "my edits", 0)
}

func TestSharedShortcutConsent(t *testing.T) {
	for _, tc := range []string{"occupied", "changed", "owned", "wrong profile", "symlink"} {
		t.Run(tc, func(t *testing.T) {
			s, o, r, b, c := sharedFixture(t)
			path := filepath.Join(o.LocalDir, c.Path)
			switch tc {
			case "occupied":
				if err := os.Mkdir(path, 0700); err != nil {
					t.Fatal(err)
				}
			case "changed":
				link := r.files["link"]
				link.TargetID = "other"
				r.files["link"] = link
				r.files["other"] = drive.File{ID: "other", MIMEType: drive.FolderMIME}
			case "owned":
				link := r.files["link"]
				link.TargetID = "folder"
				r.files["link"] = link
				c.Key = newSharedFolder(Entry{Path: "Scores", Remote: link}).key()
			case "wrong profile":
				b.RemoteRoot = "another"
			case "symlink":
				if err := os.Symlink(t.TempDir(), path); err != nil {
					t.Fatal(err)
				}
			}
			if err := s.SetShortcut(context.Background(), o.ProfileDir, b, c.Key, true); err == nil {
				t.Fatal("unsafe approval")
			}
			if len(testProfileState(t, o).Shared) > 0 || r.downloads != 2 || r.mutations != 0 {
				t.Fatal("changed profile or Drive")
			}
		})
	}
}

func TestSharedShortcutRecovery(t *testing.T) {
	s, o, r, b, c := sharedFixture(t)
	ctx := context.Background()
	if err := s.SetShortcut(ctx, o.ProfileDir, b, c.Key, true); err != nil {
		t.Fatal(err)
	}
	for i := range 2 {
		if i == 1 {
			r.put("song", "song.pdf", "set", "revised")
		}
		want := r.data["song"]
		r.data["song"] = "bad"
		if _, err := s.RunExisting(ctx, o.ProfileDir, b, false); err != nil {
			t.Fatal(err)
		}
		state := testProfileState(t, o)
		if !state.sharedRecovery() || len(state.SkippedFiles) != 1 {
			t.Fatal("failed transfer lost its recovery state")
		}
		if err := s.SetShortcut(ctx, o.ProfileDir, b, c.Key, false); err == nil {
			t.Fatal("stopped with recovery pending")
		}
		if i == 0 {
			want = "new revision after interruption"
			r.put("song", "song.pdf", "set", want)
		} else {
			r.data["song"] = want
		}
		if _, err := s.RunExisting(ctx, o.ProfileDir, b, true); err != nil {
			t.Fatal(err)
		}
		state = testProfileState(t, o)
		if state.sharedRecovery() || len(state.SkippedFiles) > 0 {
			t.Fatal("retry did not complete")
		}
		data, err := os.ReadFile(filepath.Join(o.LocalDir, "Scores", "Set", "song.pdf"))
		if err != nil || string(data) != want || r.mutations != 0 {
			t.Fatalf("recovered %q %v", data, err)
		}
	}
}

func TestSharedShortcutTraversal(t *testing.T) {
	s, o, r, b, c := sharedFixture(t)
	ctx := context.Background()
	if err := s.SetShortcut(ctx, o.ProfileDir, b, c.Key, true); err != nil {
		t.Fatal(err)
	}
	link := r.files["link"]
	link.ID = "alias"
	link.Name = "Duplicate"
	r.files["alias"] = link
	if err := s.SetShortcut(ctx, o.ProfileDir, b, newSharedFolder(Entry{Path: link.Name, Remote: link}).key(), true); err == nil {
		t.Fatal("duplicate target accepted")
	}
	delete(r.files, "alias")
	r.put("bad", "../escape", "band", "unsafe")
	if _, err := s.RunExisting(ctx, o.ProfileDir, b, false); err != nil {
		t.Fatal(err)
	}
	if r.downloads != 2 || len(testProfileState(t, o).SkippedFiles) != 1 {
		t.Fatal("unsafe listing was used")
	}
	delete(r.files, "bad")
	link.Parents = []string{"band"}
	r.files["alias"] = link
	large := r.files["song"]
	large.ID = "big"
	large.Name = "big"
	large.Size = sharedFileLimit + 1
	r.files["big"] = large
	if _, err := s.RunExisting(ctx, o.ProfileDir, b, true); err != nil {
		t.Fatal(err)
	}
	state := testProfileState(t, o)
	if r.downloads != 3 || len(state.SkippedFiles) != 2 || state.SkippedFiles[0].Reason != "nested-shortcut" || state.SkippedFiles[1].Reason != "shared-limit" {
		t.Fatalf("warnings %+v", state.SkippedFiles)
	}
	if err := os.Rename(filepath.Join(o.LocalDir, c.Path), filepath.Join(o.LocalDir, "Moved")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RunExisting(ctx, o.ProfileDir, b, true); err == nil || r.mutations != 0 {
		t.Fatal("moved shared folder entered upload plan")
	}
}

func TestSharedShortcutAncestor(t *testing.T) {
	s, o, r, b, _ := sharedFixture(t)
	ctx := context.Background()
	link := r.files["link"]
	link.Parents = []string{"folder"}
	r.files["link"] = link
	choices, err := s.Shortcuts(ctx, o.ProfileDir, b)
	if err != nil || len(choices) != 1 || choices[0].Path != "old/Scores" {
		t.Fatal("missing nested choice", err)
	}
	if err = s.SetShortcut(ctx, o.ProfileDir, b, choices[0].Key, true); err != nil {
		t.Fatal(err)
	}
	if _, err = s.RunExisting(ctx, o.ProfileDir, b, true); err != nil {
		t.Fatal(err)
	}
	if err = os.Rename(filepath.Join(o.LocalDir, "old"), filepath.Join(filepath.Dir(o.LocalDir), "retained")); err != nil {
		t.Fatal(err)
	}
	if _, err = s.RunExisting(ctx, o.ProfileDir, b, true); err == nil || r.mutations != 0 {
		t.Fatal("trashed ancestor of a shared folder")
	}
}

func TestSharedShortcutRecoveryWithoutAccess(t *testing.T) {
	s, o, r, b, c := sharedFixture(t)
	ctx := context.Background()
	if err := s.SetShortcut(ctx, o.ProfileDir, b, c.Key, true); err != nil {
		t.Fatal(err)
	}
	r.data["song"] = "bad"
	if _, err := s.RunExisting(ctx, o.ProfileDir, b, false); err != nil {
		t.Fatal(err)
	}
	if !testProfileState(t, o).sharedRecovery() {
		t.Fatal("expected interrupted download")
	}
	delete(r.files, "band")
	if _, err := s.RunExisting(ctx, o.ProfileDir, b, false); err != nil {
		t.Fatal(err)
	}
	if err := s.SetShortcut(ctx, o.ProfileDir, b, c.Key, false); err != nil {
		t.Fatal(err)
	}
	if r.mutations != 0 {
		t.Fatal("unexpected Drive writes during local recovery")
	}
}

func TestSharedReplacementOfflineRollback(t *testing.T) {
	for _, backedUp := range []bool{false, true} {
		ex, _, _ := interruptedMetadataReplacement(t, backedUp)
		ex.api = nil
		ex.shared = true
		if err := ex.recoverSharedReplacement(context.Background(), *ex.state.Transaction); err != nil {
			t.Fatal(err)
		}
		data, err := ex.root.ReadFile("file.txt")
		if err != nil || string(data) != "old bytes" || ex.state.Transaction != nil {
			t.Fatalf("rollback %q %v", data, err)
		}
	}
}

func TestSharedRootPublicationInterruptions(t *testing.T) {
	for _, stop := range []string{"mkdir", "identified", "marked", "published", "occupied"} {
		t.Run(stop, func(t *testing.T) {
			s, o, r, b, c := sharedFixture(t)
			ctx := context.Background()
			if err := s.SetShortcut(ctx, o.ProfileDir, b, c.Key, true); err != nil {
				t.Fatal(err)
			}
			state := testProfileState(t, o)
			f := &state.Shared[0]
			root, err := os.OpenRoot(o.LocalDir)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = root.Close() }()
			stage := f.stagePath()
			if err = root.Mkdir(stage, 0700); err != nil {
				t.Fatal(err)
			}
			if stop != "mkdir" {
				info, err := root.Stat(stage)
				if err != nil {
					t.Fatal(err)
				}
				id, err := fileIdentity(info)
				if err != nil {
					t.Fatal(err)
				}
				f.Stage = &id
				if err = saveState(o.ProfileDir, state); err != nil {
					t.Fatal(err)
				}
				if stop != "identified" {
					if err = markSharedRoot(root, stage, id); err != nil {
						t.Fatal(err)
					}
				}
			}
			if stop == "published" {
				if err = moveNoReplace(root, stage, f.Path); err != nil {
					t.Fatal(err)
				}
			}
			if stop == "occupied" {
				if err = root.Mkdir(f.Path, 0700); err != nil {
					t.Fatal(err)
				}
			}
			if _, err = s.RunExisting(ctx, o.ProfileDir, b, true); err != nil {
				t.Fatal(err)
			}
			after := testProfileState(t, o)
			if r.mutations != 0 {
				t.Fatal("staging directory uploaded")
			}
			if stop == "occupied" {
				if len(after.SkippedFiles) != 1 || after.Shared[0].Root != nil || r.downloads != 2 {
					t.Fatal("adopted existing directory")
				}
				return
			}
			if after.Shared[0].Root == nil || after.Shared[0].Stage != nil || r.downloads != 3 || len(after.SkippedFiles) != 0 {
				t.Fatal("failed to resume shared folder initialization")
			}
		})
	}
}

func TestSharedPublishedDownloadAfterRemoteChange(t *testing.T) {
	s, o, r, b, c := sharedFixture(t)
	ctx := context.Background()
	if err := s.SetShortcut(ctx, o.ProfileDir, b, c.Key, true); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RunExisting(ctx, o.ProfileDir, b, false); err != nil {
		t.Fatal(err)
	}
	state := testProfileState(t, o)
	f := &state.Shared[0]
	published := f.Completed[1]
	f.Completed = f.Completed[:1]
	f.Pending = &Pending{Phase: "verified", VerifiedSHA256: published.SHA256, TempPath: "Set/.grove-download-stage", Entry: Entry{Path: published.Path, Remote: r.files["song"]}}
	if err := saveState(o.ProfileDir, state); err != nil {
		t.Fatal(err)
	}
	delete(r.files, "song")
	if _, err := s.RunExisting(ctx, o.ProfileDir, b, true); err != nil {
		t.Fatal(err)
	}
	state = testProfileState(t, o)
	if state.sharedRecovery() || len(state.Shared[0].Completed) != 2 || len(state.SkippedFiles) != 1 || r.mutations != 0 {
		t.Fatal("published copy stranded")
	}
	if err := s.SetShortcut(ctx, o.ProfileDir, b, c.Key, false); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(o.LocalDir, c.Path, published.Path))
	if err != nil || string(data) != "notes" {
		t.Fatal("lost published copy")
	}
}
