package syncengine

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestIgnoreSyntax(t *testing.T) {
	rules, err := compileIgnore("# example\r\n*.tmp\nnode_modules/\n/build/\nsrc/**/x?.go\n/logs/*\n")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"a.tmp", "dir/.a.tmp", "node_modules/pkg", "dir/node_modules/lib", "build/file", "src/x1.go", "src/a/b/x2.go", "logs/latest"} {
		if !rules.matches(p, false) {
			t.Errorf("missed %s", p)
		}
	}
	for _, p := range []string{"nested/build/file", "a.tmpx", "node_modules", "src/x.go", "src/x11.go", "dir/src/x1.go", "file.TMP"} {
		if rules.matches(p, false) {
			t.Errorf("unexpected %s", p)
		}
	}
	if !rules.matches("node_modules", true) || rules.matches("logs", true) {
		t.Error("directory mismatch")
	}
	for _, p := range []string{"!file", "../up", "a//b", "[ab]", "dir\\file", "a**b", "/", "dir/./x"} {
		if _, err := compileIgnore(p); err == nil {
			t.Errorf("accepted %q", p)
		}
	}
}

func applyIgnore(t *testing.T, s Service, o Options, rules string) IgnorePreview {
	t.Helper()
	b := testProfileState(t, o).Binding
	view, err := s.PreviewIgnore(t.Context(), o.ProfileDir, b, &rules)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.ReplaceManagedIgnore(t.Context(), o.ProfileDir, b, view); err != nil {
		t.Fatal(err)
	}
	return view
}

func TestIgnoreSelectedTransfers(t *testing.T) {
	s, o, api := selectedFixture(t)
	ctx := t.Context()
	for _, p := range []string{"chosen/doc", "chosen/edit.tmp", "chosen/add", "outside.tmp"} {
		if err := os.WriteFile(filepath.Join(o.LocalDir, p), []byte("edit"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	view := applyIgnore(t, s, o, "*.tmp\nchosen/doc")
	if !slices.Equal(view.Paths, []string{"chosen/doc", "chosen/edit.tmp"}) {
		t.Fatal(view.Paths)
	}
	if _, err := s.Run(ctx, o); err != nil {
		t.Fatal(err)
	}
	if api.updates != 0 || api.created.Name != "add" || string(api.data) != "old" {
		t.Fatal("incorrect upload")
	}
	b := testProfileState(t, o).Binding
	for _, rules := range []string{"chosen/", "!"} {
		if _, err := s.PreviewIgnore(ctx, o.ProfileDir, b, &rules); err == nil {
			t.Fatal("unsafe preview")
		}
	}
	if err := s.ReplaceManagedIgnore(ctx, o.ProfileDir, b, view); err == nil {
		t.Fatal("stale preview accepted")
	}
}

func TestIgnoreReconcile(t *testing.T) {
	for _, scenario := range []string{"both", "missing", "new local", "remote"} {
		t.Run(scenario, func(t *testing.T) {
			s, o, r := httpService(t)
			ctx := t.Context()
			if _, err := s.Run(ctx, o); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(o.LocalDir, "old", "a")
			view := applyIgnore(t, s, o, "old/\n*.tmp")
			if !slices.Equal(view.Paths, []string{"old"}) {
				t.Fatal(view.Paths)
			}
			r.put("a", "a", "folder", "cloud")
			r.put("c", "new.tmp", "root", "hidden")
			r.put("d", "visible", "root", "visible")
			switch scenario {
			case "both":
				if err := os.WriteFile(path, []byte("edit"), 0600); err != nil {
					t.Fatal(err)
				}
			case "missing":
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
			case "new local":
				if err := os.WriteFile(filepath.Join(o.LocalDir, "old", "extra"), []byte("local"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			for _, o.TwoWay = range []bool{false, true} {
				if _, err := s.Run(ctx, o); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := os.Stat(filepath.Join(o.LocalDir, "new.tmp")); !os.IsNotExist(err) {
				t.Fatal("downloaded ignored item")
			}
			if data, err := os.ReadFile(filepath.Join(o.LocalDir, "visible")); err != nil || string(data) != "visible" {
				t.Fatal("missing visible download")
			}
			if len(testProfileState(t, o).Completed) != 4 {
				t.Fatal("lost baseline")
			}
			applyIgnore(t, s, o, "*.tmp")
			if _, err := s.Run(ctx, o); err == nil {
				t.Fatal("allowed early two-way")
			}
			state := testProfileState(t, o)
			_, err := s.RunExisting(ctx, o.ProfileDir, state.Binding, true)
			blocked := scenario == "both" || scenario == "new local"
			if (err != nil) != blocked || r.mutations != 0 || testProfileState(t, o).Selection.NeedsDownload() != blocked {
				t.Fatalf("reconcile err=%v mutations=%d", err, r.mutations)
			}
			want := map[string]string{"both": "edit", "missing": "cloud", "remote": "cloud", "new local": "old"}[scenario]
			if data, err := os.ReadFile(path); err != nil || string(data) != want {
				t.Fatalf("got %s want %s %v", data, want, err)
			}
		})
	}
}

func TestIgnorePreviewChangesAndAncestorDeletion(t *testing.T) {
	s, o, r := httpService(t)
	ctx := t.Context()
	if _, err := s.Run(ctx, o); err != nil {
		t.Fatal(err)
	}
	b := testProfileState(t, o).Binding
	rules := "old/a\n*.tmp"
	v, err := s.PreviewIgnore(ctx, o.ProfileDir, b, &rules)
	if err != nil {
		t.Fatal(err)
	}
	r.put("tmp", "a.tmp", "root", "hidden")
	if s.ReplaceManagedIgnore(ctx, o.ProfileDir, b, v) == nil {
		t.Fatal("changed matches accepted")
	}
	if testProfileState(t, o).Selection != nil {
		t.Fatal("stale preview changed profile")
	}
	applyIgnore(t, s, o, rules)
	if err := os.Rename(filepath.Join(o.LocalDir, "old"), filepath.Join(o.LocalDir, "moved")); err != nil {
		t.Fatal(err)
	}
	o.TwoWay = true
	if _, err := s.Run(ctx, o); err == nil || r.mutations != 0 {
		t.Fatal("trashed ignored child")
	}
}

func TestIgnoreDirectoryCollision(t *testing.T) {
	s, o, r := httpService(t)
	ctx := t.Context()
	if _, err := s.Run(ctx, o); err != nil {
		t.Fatal(err)
	}
	applyIgnore(t, s, o, "old/\nb/")
	if err := os.Rename(filepath.Join(o.LocalDir, "b"), filepath.Join(o.LocalDir, "renamed")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(o.LocalDir, "b"), 0700); err != nil {
		t.Fatal(err)
	}
	o.TwoWay = true
	if _, err := s.Run(ctx, o); err == nil || r.mutations != 0 || len(testProfileState(t, o).Conflicts) != 0 {
		t.Fatal("ignored directory interpreted as file deletion")
	}
}

func TestIgnoreCollisionOutsideSelection(t *testing.T) {
	s, o, r := httpService(t)
	ctx := t.Context()
	other := r.files["folder"]
	other.ID, other.Name = "other", "selected"
	r.files["other"] = other
	if _, err := s.Run(ctx, o); err != nil {
		t.Fatal(err)
	}
	applyIgnore(t, s, o, "old/")
	if err := s.ReplaceSelection(ctx, o.ProfileDir, []string{"other"}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(o.LocalDir, "old")
	if err := os.Rename(path, path+"-saved"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("retained"), 0600); err != nil {
		t.Fatal(err)
	}
	r.put("new", "new", "other", "selected")
	if _, err := s.Run(ctx, o); err != nil {
		t.Fatal(err)
	}
	o.TwoWay = true
	if _, err := s.Run(ctx, o); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(filepath.Join(o.LocalDir, "selected", "new")); err != nil || string(data) != "selected" {
		t.Fatal("selected download blocked")
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "retained" || r.mutations != 0 {
		t.Fatal("changed excluded file")
	}
}

func TestIgnoreRecursiveSuffixRequiresDescendant(t *testing.T) {
	rules, err := compileIgnore("src/**")
	if err != nil {
		t.Fatal(err)
	}
	if rules.matches("src", true) || rules.matches("other/src/file", false) || !rules.matches("src/a/b", false) {
		t.Fatal("recursive suffix lost its root or matched the directory itself")
	}
	if _, err := compileIgnore("# first\n\nsrc/**a"); err == nil || err.Error() != "unsupported ignore pattern on line 3" {
		t.Fatalf("pattern error: %v", err)
	}
}
