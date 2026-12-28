package syncengine

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"
	"time"

	"github.com/torfstack/grove/internal/drive"
)

type reliabilityDrive struct {
	*uploadAPI
	files                          []drive.File
	contents                       map[string]string
	offline, incomplete, interrupt bool
	downloads                      int
}

func (d *reliabilityDrive) Get(ctx context.Context, id string) (drive.File, error) {
	if d.offline {
		return drive.File{}, errors.New("fixture offline")
	}
	if id == "root" || id == d.file.ID {
		return d.uploadAPI.Get(ctx, id)
	}
	for _, f := range d.files {
		if f.ID == id {
			return f, nil
		}
	}
	return drive.File{}, errors.New("unknown fixture file")
}

func (d *reliabilityDrive) List(context.Context, string, string) (drive.Page, error) {
	if d.incomplete {
		return drive.Page{Incomplete: true}, nil
	}
	return drive.Page{Files: append(d.files, d.file)}, nil
}

func (d *reliabilityDrive) Download(ctx context.Context, id string, w io.Writer) error {
	d.downloads++
	if d.interrupt {
		if _, err := io.WriteString(w, "partial"); err != nil {
			return err
		}
		return io.ErrUnexpectedEOF
	}
	if id == d.file.ID {
		return d.uploadAPI.Download(ctx, id, w)
	}
	_, err := io.WriteString(w, d.contents[id])
	return err
}

func (d *reliabilityDrive) change(index, version int) {
	f := d.files[index]
	data := fmt.Sprintf("%s revision %d", f.ID, version)
	f.Version = strconv.Itoa(version)
	f.HeadRevisionID = "rev-" + f.Version
	f.Size = int64(len(data))
	f.MD5 = md5Hex([]byte(data))
	d.contents[f.ID] = data
	d.files[index] = f
}

func TestSustainedSync(t *testing.T) {
	if os.Getenv("GROVE_RELIABILITY") != "1" {
		t.Skip("set GROVE_RELIABILITY=1 for sustained offline acceptance")
	}
	for _, mode := range []string{"download", "two-way"} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()
			opts, registry := options(t)
			edit := file("edit", "edit")
			edit.Size, edit.MD5 = 3, md5Hex([]byte("old"))
			fixture := &reliabilityDrive{
				uploadAPI: &uploadAPI{
					file: edit, data: []byte("old"), pinned: map[string]bool{},
					revisions: []drive.Revision{{ID: "rev-1", MD5: edit.MD5, ModifiedTime: edit.ModifiedTime, Size: 3, HasSize: true}},
				},
				contents: map[string]string{},
			}
			for i := range 999 {
				name := fmt.Sprintf("item-%04d", i)
				fixture.files = append(fixture.files, file(name, name))
				fixture.change(i, 1)
			}
			run := func() error { _, err := testRun(t.Context(), opts, fixture, registry); return err }
			syncOK := func() {
				t.Helper()
				if err := run(); err != nil {
					t.Fatal(err)
				}
			}
			start := time.Now()
			syncOK()
			opts.TwoWay = mode == "two-way"
			local := filepath.Join(opts.LocalDir, "edit")
			cycles, writes := 0, 0
			deadline := time.Now().Add(2 * time.Minute)
			for time.Now().Before(deadline) || cycles < 12 {
				cycles++
				previousWrites := writes
				fixture.change(cycles%len(fixture.files), cycles+1)
				if opts.TwoWay && writes < 6 && cycles%2 == 1 {
					writes++
					if err := os.WriteFile(local, []byte(fmt.Sprintf("local edit %d", writes)), 0600); err != nil {
						t.Fatal(err)
					}
				}
				if cycles%10 == 1 {
					fixture.offline = true
					for range 3 {
						if run() == nil {
							t.Fatal("offline attempt succeeded")
						}
					}
					fixture.offline = false
					fixture.incomplete = true
					if run() == nil {
						t.Fatal("incomplete scan succeeded")
					}
					fixture.incomplete = false
					if fixture.trashCalls != 0 || fixture.updates != previousWrites {
						t.Fatal("unsafe mutation during failed scan")
					}
					attempts := fixture.downloads
					fixture.interrupt = true
					if run() == nil || fixture.downloads == attempts {
						t.Fatal("expected interrupted download")
					}
					fixture.interrupt = false
				}
				syncOK()
				if fixture.updates != writes || fixture.trashCalls != 0 {
					t.Fatal("unexpected remote mutation count")
				}
			}
			before := fixture.downloads
			syncOK()
			if fixture.downloads != before || fixture.updates != writes || fixture.trashCalls != 0 {
				t.Fatal("sync did not settle")
			}
			entries, err := os.ReadDir(opts.LocalDir)
			if err != nil || len(entries) != 1000 {
				t.Fatalf("unexpected local tree: %d %v", len(entries), err)
			}
			fixture.contents["edit"] = string(fixture.data)
			for name, want := range fixture.contents {
				got, err := os.ReadFile(filepath.Join(opts.LocalDir, name))
				if err != nil || string(got) != want {
					t.Fatalf("tree mismatch at %s", name)
				}
			}
			if opts.TwoWay && string(fixture.data) != "local edit 6" {
				t.Fatal("lost upload")
			}
			if opts.TwoWay {
				if err := os.WriteFile(local, []byte("local conflict"), 0600); err != nil {
					t.Fatal(err)
				}
				fixture.data = []byte("remote conflict")
				fixture.file.Version = "8"
				fixture.file.HeadRevisionID = "rev-8"
				fixture.file.Size = int64(len(fixture.data))
				fixture.file.MD5 = md5Hex(fixture.data)
				syncOK()
				syncOK()
				state := testProfileState(t, opts)
				got, err := os.ReadFile(local)
				if err != nil || string(got) != "local conflict" || string(fixture.data) != "remote conflict" || len(state.Conflicts) != 1 || fixture.updates != writes || fixture.trashCalls != 0 {
					t.Fatal("conflicting changes were not preserved")
				}
			}
			var stats runtime.MemStats
			runtime.ReadMemStats(&stats)
			t.Logf("files=1000 cycles=%d elapsed=%v uploads=%d downloads=%d process_heap_bytes=%d", cycles, time.Since(start), writes, fixture.downloads, stats.HeapAlloc)
		})
	}
}
