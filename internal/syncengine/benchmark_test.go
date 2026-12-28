package syncengine

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/torfstack/grove/internal/drive"
)

const benchmarkFiles = 1000

type benchmarkDrive struct {
	treeAPI
	listings  map[string][]drive.File
	byID      map[string]*drive.File
	contents  map[string]string
	downloads int
}

func newBenchmarkDrive(nested bool) *benchmarkDrive {
	d := &benchmarkDrive{
		treeAPI:  tree(),
		listings: make(map[string][]drive.File),
		byID:     make(map[string]*drive.File),
		contents: make(map[string]string),
	}
	add := func(parent string, f drive.File) {
		f.Parents = []string{parent}
		query := drive.ChildrenQuery(parent)
		d.listings[query] = append(d.listings[query], f)
	}
	for i := range benchmarkFiles {
		parent := "root"
		if nested {
			group := fmt.Sprintf("group-%02d", i/100)
			if i%100 == 0 {
				add(parent, drive.File{ID: group, Name: group, MIMEType: drive.FolderMIME, OwnedByMe: true})
			}
			parent = fmt.Sprintf("folder-%03d", i/10)
			if i%10 == 0 {
				add(group, drive.File{ID: parent, Name: parent, MIMEType: drive.FolderMIME, OwnedByMe: true})
			}
		}
		name := fmt.Sprintf("item-%04d", i)
		add(parent, file(name, name))
	}
	d.byID["root"] = &d.root
	for _, files := range d.listings {
		for i := range files {
			f := &files[i]
			d.byID[f.ID] = f
			if f.MIMEType != drive.FolderMIME {
				d.revise(f.ID, 1)
			}
		}
	}
	return d
}

func (d *benchmarkDrive) revise(id string, version int) {
	f := d.byID[id]
	data := fmt.Sprintf("%s revision %08d", id, version)
	f.Version = strconv.Itoa(version)
	f.HeadRevisionID = "rev-" + f.Version
	f.Size, f.MD5 = int64(len(data)), md5Hex([]byte(data))
	d.contents[id] = data
}

func (d *benchmarkDrive) Get(_ context.Context, id string) (drive.File, error) {
	f, ok := d.byID[id]
	if !ok {
		return drive.File{}, fmt.Errorf("unknown benchmark object %q", id)
	}
	return *f, nil
}

func (d *benchmarkDrive) List(_ context.Context, query, _ string) (drive.Page, error) {
	return drive.Page{Files: d.listings[query]}, nil
}

func (d *benchmarkDrive) Download(_ context.Context, id string, w io.Writer) error {
	d.downloads++
	_, err := io.WriteString(w, d.contents[id])
	return err
}

func (d *benchmarkDrive) verify(b *testing.B, root string) {
	b.Helper()
	for id, want := range d.contents {
		path := id
		for parent := d.byID[id].Parents[0]; parent != "root"; parent = d.byID[parent].Parents[0] {
			path = filepath.Join(parent, path)
		}
		data, err := os.ReadFile(filepath.Join(root, path))
		if err != nil || string(data) != want {
			b.Fatalf("wrong local content for %s: %v", path, err)
		}
	}
}

func BenchmarkSync(b *testing.B) {
	for _, layout := range []string{"Flat", "Nested"} {
		b.Run(fmt.Sprintf("%s%d", layout, benchmarkFiles), func(b *testing.B) {
			for _, phase := range []string{"Initial", "Idle", "Update"} {
				b.Run(phase, func(b *testing.B) {
					benchmarkSync(b, newBenchmarkDrive(layout == "Nested"), phase)
				})
			}
		})
	}
}

func benchmarkSync(b *testing.B, d *benchmarkDrive, phase string) {
	ctx := b.Context()
	opts, registry := options(b)
	initial := Result{Downloaded: benchmarkFiles, CreatedDirectories: len(d.listings) - 1}
	want := initial
	if phase != "Initial" {
		got, err := testRun(ctx, opts, d, registry)
		if err != nil || got != initial {
			b.Fatalf("populate: %+v, %v", got, err)
		}
		want = Result{Skipped: benchmarkFiles}
		if phase == "Update" {
			want = Result{Skipped: benchmarkFiles - 1, Downloaded: 1, Updated: 1}
		}
	}
	version := 1
	b.ReportAllocs()
	for b.Loop() {
		b.StopTimer()
		if phase == "Update" {
			version++
			d.revise("item-0000", version)
		}
		d.downloads = 0
		b.StartTimer()
		got, err := testRun(ctx, opts, d, registry)
		b.StopTimer()
		if err != nil || got != want || d.downloads != want.Downloaded {
			b.Fatalf("sync: %+v, %v, downloads=%d, want %+v", got, err, d.downloads, want)
		}
		d.verify(b, opts.LocalDir)
		if phase == "Initial" {
			opts, registry = options(b)
		}
		b.StartTimer()
	}
}
