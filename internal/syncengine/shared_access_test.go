package syncengine

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/torfstack/grove/internal/drive"
)

func TestSharedDiscoveryAndAliases(t *testing.T) {
	s, o, r, b, _ := sharedFixture(t)
	s.SharedAccess = true
	ctx := context.Background()
	link := r.files["link"]
	link.ID = "alias"
	link.Name = "Setlists"
	r.files["alias"] = link
	if _, err := s.RunExisting(ctx, o.ProfileDir, b, true); err != nil {
		t.Fatal(err)
	}
	report, err := s.InspectProfile(ctx, o.ProfileDir)
	if err != nil || len(report.Shortcuts) != 2 || len(report.SkippedFiles) != 0 || r.downloads != 2 || r.mutations != 0 {
		t.Fatal("automatic discovery", err)
	}
	first, alias := report.Shortcuts[0], report.Shortcuts[1]
	if first.Enabled || alias.Primary != first.Path || alias.Key != first.Key {
		t.Fatalf("bad choices %+v", report.Shortcuts)
	}
	path := filepath.Join(o.LocalDir, "Setlists")
	if dest, err := os.Readlink(path); err != nil || dest != "Scores" {
		t.Fatal("expected relative alias", dest, err)
	}
	if err = s.SetShortcut(ctx, o.ProfileDir, b, alias.Key, true); err != nil {
		t.Fatal(err)
	}
	if _, err = s.RunExisting(ctx, o.ProfileDir, b, true); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(path, "Set", "song.pdf"))
	if err != nil || string(data) != "notes" || r.downloads != 3 || r.mutations != 0 {
		t.Fatal("target was not downloaded once", err)
	}
	if err = os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err = os.Symlink("../untrusted", path); err != nil {
		t.Fatal(err)
	}
	if _, err = s.RunExisting(ctx, o.ProfileDir, b, true); err != nil {
		t.Fatal(err)
	}
	if dest, _ := os.Readlink(path); dest != "../untrusted" || r.mutations != 0 || len(testProfileState(t, o).SkippedFiles) == 0 {
		t.Fatal("adopted or replaced unrelated symlink")
	}
}

func TestSharedOptInRefusesExistingEdits(t *testing.T) {
	s, o, r, b, c := sharedFixture(t)
	ctx := context.Background()
	s.SharedAccess = true
	f := r.files["band"]
	f.CanAddChildren = true
	r.files["band"] = f
	if err := s.SetShortcut(ctx, o.ProfileDir, b, c.Key, true); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RunExisting(ctx, o.ProfileDir, b, false); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(o.LocalDir, c.Path, "private.txt"), []byte("private"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := s.SetSharedWrites(ctx, o.ProfileDir, b, c.Key, true); err == nil {
		t.Fatal("implicit upload of existing files allowed")
	}
	if testProfileState(t, o).Shared[0].TwoWay || r.mutations != 0 {
		t.Fatal("approval persisted")
	}
}

func TestSharedDesktopInitialDiscovery(t *testing.T) {
	s, o, r := httpService(t)
	s.SharedAccess = true
	ctx := context.Background()
	r.files["shared"] = drive.File{ID: "shared", Name: "Scores", MIMEType: drive.ShortcutMIME, TargetID: "band", TargetMIME: drive.FolderMIME, OwnedByMe: true, Parents: []string{"folder"}}
	r.files["own"] = drive.File{ID: "own", Name: "Other", MIMEType: drive.ShortcutMIME, TargetID: "folder", TargetMIME: drive.FolderMIME, OwnedByMe: true, Parents: []string{"root"}}
	if _, err := s.Run(ctx, o); err != nil {
		t.Fatal(err)
	}
	state := testProfileState(t, o)
	if len(state.Shared) != 2 || len(state.SkippedFiles) != 0 || r.downloads != 2 || r.mutations != 0 {
		t.Fatal("unexpected initial shared transfer")
	}
	if _, err := s.RunExisting(ctx, o.ProfileDir, state.Binding, true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(o.LocalDir, "old", "Scores", sharedMarker)); err != nil {
		t.Fatal(err)
	}
}

func TestSharedSelectionClearsWriteConsent(t *testing.T) {
	s, o, a, b, c := sharedWritableFixture(t)
	ctx := context.Background()
	if err := s.ReplaceManagedSelection(ctx, o.ProfileDir, &b, []string{"folder"}); err != nil {
		t.Fatal(err)
	}
	if testProfileState(t, o).hasSharedWrites() {
		t.Fatal("saved write consent after selection changed")
	}
	if err := os.WriteFile(filepath.Join(o.LocalDir, c.Path, "private.txt"), []byte("private"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RunExisting(ctx, o.ProfileDir, b, false); err != nil {
		t.Fatal(err)
	}
	if a.creates != 0 || a.updates != 0 || a.trashCalls != 0 {
		t.Fatal("wrote excluded folder")
	}
}
