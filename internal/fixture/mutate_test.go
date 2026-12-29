package fixture

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"github.com/torfstack/grove/internal/drive"
	"io"
	"reflect"
	"testing"
)

type mutationFake struct {
	*fakeDrive
	updates   int
	uncertain bool
	ignored   bool
}

func (f *mutationFake) Update(ctx context.Context, id string, u drive.Update, content io.Reader) (drive.File, error) {
	r, err := LoadRun(f.runDir)
	if err != nil || r.Change == nil || r.Change.Pending == nil {
		return drive.File{}, errors.New("update intent missing")
	}
	v := f.files[id]
	if f.ignored {
		return v, nil
	}
	v.Name = u.Name
	if u.AddParent != "" {
		v.Parents = []string{u.AddParent}
	}
	v.Version = "2"
	if content != nil {
		b, err := io.ReadAll(content)
		if err != nil {
			return drive.File{}, err
		}
		f.content[id] = b
		v.Size = int64(len(b))
		sum := md5.Sum(b)
		v.MD5 = hex.EncodeToString(sum[:])
	}
	f.files[id] = v
	f.updates++
	if f.uncertain {
		return drive.File{}, errors.New("uncertain update")
	}
	return v, nil
}
func changedFixture(t *testing.T) Verified {
	v := baseline(t)
	v.Manifest.Entries = append([]Entry(nil), v.Manifest.Entries...)
	for i := range v.Manifest.Entries {
		e := &v.Manifest.Entries[i]
		if e.Kind == "file" && e.Size > 0 {
			e.Name = "renamed-" + e.Name
			break
		}
	}
	v.Manifest.Entries = append(v.Manifest.Entries, Entry{ID: "added", Parent: "root", Name: "added", Kind: "folder"})
	return v
}
func TestFixtureChangesOwnedOnly(t *testing.T) {
	for _, mode := range []string{"unknown", "ownership", "parent", "incomplete"} {
		t.Run(mode, func(t *testing.T) {
			base, dir, r := seedFake(t)
			api := &mutationFake{fakeDrive: base}
			before := map[string]drive.File{}
			for id, f := range base.files {
				before[id] = f
			}
			switch mode {
			case "unknown":
				base.files["unknown"] = drive.File{ID: "unknown", Parents: []string{r.Objects[0].RemoteID}}
			case "ownership":
				f := base.files[r.Objects[1].RemoteID]
				f.Properties = map[string]string{}
				base.files[f.ID] = f
			case "parent":
				f := base.files[r.Objects[1].RemoteID]
				f.Parents = []string{"outside"}
				base.files[f.ID] = f
			case "incomplete":
				base.failList = true
			}
			if err := ApplyChanges(context.Background(), api, dir, changedFixture(t)); err == nil || api.updates != 0 {
				t.Fatal("unsafe mutation accepted")
			}
			if len(base.files) < len(before) {
				t.Fatal("data removed")
			}
		})
	}
}
func TestFixtureChangesAndReconciliation(t *testing.T) {
	for _, uncertain := range []bool{false, true} {
		t.Run(map[bool]string{false: "confirmed", true: "uncertain"}[uncertain], func(t *testing.T) {
			base, dir, _ := seedFake(t)
			api := &mutationFake{fakeDrive: base, uncertain: uncertain}
			target := changedFixture(t)
			err := ApplyChanges(context.Background(), api, dir, target)
			if uncertain {
				if err == nil {
					t.Fatal("ambiguous update accepted")
				}
				api.uncertain = false
				if _, err = Inspect(context.Background(), api, dir); err != nil {
					t.Fatal("reconcile", err)
				}
				err = ApplyChanges(context.Background(), api, dir, target)
			}
			if err != nil {
				t.Fatal(err)
			}
			r, err := LoadRun(dir)
			if err != nil || !reflect.DeepEqual(r.Manifest, target.Manifest) {
				t.Fatal("target manifest not committed", err)
			}
			if _, err = Inspect(context.Background(), api, dir); err != nil {
				t.Fatal(err)
			}
			if err = Cleanup(context.Background(), api, dir); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestFixtureRejectsMalformedChange(t *testing.T) {
	api, dir, r := seedFake(t)
	r.Change = &Change{Target: changedFixture(t).Manifest, Pending: &Mutation{Before: r.Manifest.Entries[1], After: r.Manifest.Entries[1], Object: Object{LogicalID: "unowned", RemoteID: "other"}}}
	if err := saveRun(dir, r); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadRun(dir); err == nil {
		t.Fatal("unowned update journal accepted")
	}
	if len(api.trash) != 0 {
		t.Fatal("data removed")
	}
}

func TestFixtureUnchangedUpdateNotCommitted(t *testing.T) {
	base, dir, original := seedFake(t)
	api := &mutationFake{fakeDrive: base, ignored: true}
	if err := ApplyChanges(context.Background(), api, dir, changedFixture(t)); err == nil {
		t.Fatal("unapplied update accepted")
	}
	got, err := LoadRun(dir)
	if err != nil {
		t.Fatal(err)
	}
	originalEntries := runEntries(original)
	gotEntries := runEntries(got)
	for id, entry := range originalEntries {
		if !reflect.DeepEqual(entry, gotEntries[id]) {
			t.Fatal("unapplied update recorded")
		}
	}
}

func TestApplyChangesRejectsRootRenameBeforeMutation(t *testing.T) {
	base, dir, original := seedFake(t)
	api := &mutationFake{fakeDrive: base}
	target := changedFixture(t)
	for i, e := range target.Manifest.Entries {
		if e.Parent == "" {
			target.Manifest.Entries[i].Name = "renamed-root"
		}
	}
	if err := ApplyChanges(context.Background(), api, dir, target); err == nil {
		t.Fatal("root rename accepted")
	}
	saved, err := LoadRun(dir)
	if err != nil || !reflect.DeepEqual(saved, original) || api.updates != 0 || len(api.files) != len(original.Objects) {
		t.Fatal("rejected update changed fixture", err)
	}
}

func TestApplyChangesPreservesUncertainUpdate(t *testing.T) {
	base, dir, _ := seedFake(t)
	api := &mutationFake{fakeDrive: base, uncertain: true}
	target := changedFixture(t)
	if err := ApplyChanges(context.Background(), api, dir, target); err == nil {
		t.Fatal("expected uncertain update")
	}
	saved, err := LoadRun(dir)
	if err != nil || saved.Change == nil || saved.Change.Pending == nil || !reflect.DeepEqual(saved.Change.Target, target.Manifest) {
		t.Fatal("pending update was lost", err)
	}
	api.uncertain = false
	if err := ApplyChanges(context.Background(), api, dir, target); err != nil || api.updates != 1 {
		t.Fatalf("updates=%d after resume: %v", api.updates, err)
	}
}

func TestApplyChangesMovesAndReplacesContent(t *testing.T) {
	base, dir, _ := seedFake(t)
	api := &mutationFake{fakeDrive: base}
	target := baseline(t)
	entries := runEntries(Run{Manifest: target.Manifest})
	for i, e := range target.Manifest.Entries {
		if e.ID == "empty.bin" {
			source := entries["hello.txt"]
			e.Size, e.Payload, e.SHA256 = source.Size, source.Payload, source.SHA256
			e.Parent = "nested"
			target.Manifest.Entries[i] = e
		}
	}
	if err := ApplyChanges(context.Background(), api, dir, target); err != nil || api.updates != 1 {
		t.Fatal("combined fixture move and content change", err)
	}
	if _, err := Inspect(context.Background(), api, dir); err != nil {
		t.Fatal(err)
	}
}

func TestFixtureScopeAndOrder(t *testing.T) {
	root := Entry{ID: "root", Kind: "folder", Name: "root"}
	folder := Entry{ID: "parent", Parent: "root", Kind: "folder", Name: "!before-dot"}
	child := Entry{ID: "child", Parent: "parent", Kind: "file", Name: "child"}
	m := Manifest{Version: 1, Entries: []Entry{child, folder, root}}
	ordered, err := orderedEntries(m)
	if err != nil || !reflect.DeepEqual(ordered, []Entry{root, folder, child}) || !reflect.DeepEqual(m.Entries, []Entry{child, folder, root}) {
		t.Fatalf("bad fixture order or input changed: %v", err)
	}
	for _, mode := range []string{"delete", "type", "root"} {
		t.Run(mode, func(t *testing.T) {
			target := Manifest{Version: 1, Entries: []Entry{root, folder, child}}
			switch mode {
			case "delete":
				target.Entries = target.Entries[:2]
			case "type":
				target.Entries[2].Kind = "folder"
			case "root":
				target.Entries[0].Name = "renamed"
			}
			r := Run{Manifest: m, Change: &Change{Target: target}}
			if err := validateTarget(r, target); err == nil || err.Error() != "fixture deletion, type or root changes are unsupported" {
				t.Fatalf("new change: %v", err)
			}
			if err := validateChange(r); err == nil || err.Error() != "invalid fixture change scope" {
				t.Fatalf("persisted change: %v", err)
			}
		})
	}
}
