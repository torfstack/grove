package syncengine

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/torfstack/grove/internal/drive"
)

type delayedMedia struct {
	remote                 *remoteHTTP
	active, peak, metadata atomic.Int32
	stallFirst             bool
	stallMetadata          bool
}

func (d *delayedMedia) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Path != "/drive/v3/files" && req.URL.Path != "/drive/v3/files/root" {
		metadata := req.URL.Query().Get("alt") != "media"
		if metadata {
			d.metadata.Add(1)
		}
		n := d.active.Add(1)
		defer d.active.Add(-1)
		for previous := d.peak.Load(); n > previous && !d.peak.CompareAndSwap(previous, n); previous = d.peak.Load() {
		}
		delay := 100 * time.Millisecond
		if d.stallFirst && req.URL.Path == "/drive/v3/files/a" && metadata == d.stallMetadata {
			delay = 2 * time.Second
		}
		select {
		case <-time.After(delay):
		case <-req.Context().Done():
			return nil, req.Context().Err()
		}
	}
	return bandwidthTransport{d.remote}.RoundTrip(req)
}

func TestInitialMediaWindow(t *testing.T) {
	for _, parallel := range []bool{false, true} {
		t.Run(fmt.Sprint(parallel), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				opts, registry := options(t)
				opts.InitialReadWindow = 4
				r := &remoteHTTP{files: map[string]drive.File{"root": tree().root}, data: map[string]string{}}
				for i := range 8 {
					id := fmt.Sprint(i)
					r.put(id, id, "root", "value"+id)
				}
				d := &delayedMedia{remote: r}
				var api drive.API = drive.NewClient(&http.Client{Transport: d}, drive.ClientOptions{})
				if !parallel {
					api = struct{ drive.API }{api}
				}
				start := time.Now()
				result, err := testRun(t.Context(), opts, api, registry)
				if err != nil || result.Downloaded != 8 || r.downloads != 8 {
					t.Fatalf("downloaded %d requests %d err %v", result.Downloaded, r.downloads, err)
				}
				elapsed := time.Since(start)
				t.Logf("8 media and 8 verification requests, peak %d, simulated time %v", d.peak.Load(), elapsed)
				if parallel && (d.peak.Load() != 4 || elapsed != 400*time.Millisecond) || !parallel && elapsed != 1600*time.Millisecond {
					t.Fatal("unexpected media concurrency")
				}
				for id, want := range r.data {
					data, err := os.ReadFile(filepath.Join(opts.LocalDir, id))
					if err != nil || string(data) != want {
						t.Fatal("incorrect download", err)
					}
				}
			})
		})
	}
}

func TestInitialMediaCancellationAndRetry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		opts, registry := options(t)
		opts.InitialReadWindow = 4
		r := &remoteHTTP{files: map[string]drive.File{"root": tree().root}, data: map[string]string{}}
		for _, id := range []string{"a", "b", "c", "d", "e"} {
			r.put(id, id, "root", "value")
		}
		d := &delayedMedia{remote: r}
		api := drive.NewClient(&http.Client{Transport: d}, drive.ClientOptions{})
		for _, timeout := range []time.Duration{50 * time.Millisecond, 150 * time.Millisecond} {
			ctx, cancel := context.WithTimeout(t.Context(), timeout)
			_, err := testRun(ctx, opts, api, registry)
			cancel()
			if err == nil || d.active.Load() != 0 || d.peak.Load() != 4 {
				t.Fatalf("cancellation: %v active %d peak %d", err, d.active.Load(), d.peak.Load())
			}
		}
		r.data["b"] = "too long"
		if _, err := testRun(t.Context(), opts, api, registry); !errors.Is(err, errDownloadMismatch) {
			t.Fatalf("oversized response: %v", err)
		}
		for _, id := range []string{"b", "c", "d", "e"} {
			if _, err := os.Stat(filepath.Join(opts.LocalDir, id)); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("published %s after failure", id)
			}
		}
		r.data["b"] = "value"
		if _, err := testRun(t.Context(), opts, api, registry); err != nil {
			t.Fatal(err)
		}
		for id, want := range r.data {
			data, err := os.ReadFile(filepath.Join(opts.LocalDir, id))
			if err != nil || string(data) != want {
				t.Fatal("incorrect recovered file", err)
			}
		}
	})
}

func BenchmarkInitialReads(b *testing.B) {
	for _, n := range []int{101, 1000, 10000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			r := &remoteHTTP{files: map[string]drive.File{"root": tree().root}, data: map[string]string{}}
			for i := range n {
				id := fmt.Sprintf("item-%05d", i)
				r.put(id, id, "root", fmt.Sprintf("%-1024s", id))
			}
			api := drive.NewClient(&http.Client{Transport: bandwidthTransport{r}}, drive.ClientOptions{})
			b.ReportAllocs()
			for b.Loop() {
				b.StopTimer()
				opts, registry := options(b)
				r.downloads = 0
				b.StartTimer()
				result, err := testRun(b.Context(), opts, api, registry)
				b.StopTimer()
				if err != nil || result.Downloaded != n || r.downloads != n {
					b.Fatalf("initial download: %+v %v", result, err)
				}
				for id, want := range r.data {
					data, err := os.ReadFile(filepath.Join(opts.LocalDir, id))
					if err != nil || string(data) != want {
						b.Fatal("incorrect local data")
					}
				}
				b.StartTimer()
			}
		})
	}
}

type revisionTransport struct {
	remote  *remoteHTTP
	stalled bool
	reads   atomic.Int32
}

func (tr *revisionTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Path == "/drive/v3/files/a" && tr.stalled && req.URL.Query().Get("alt") != "media" {
		time.Sleep(2 * time.Second)
	}
	if req.URL.Path == "/drive/v3/files/b" && req.URL.Query().Get("alt") != "media" {
		n := tr.reads.Add(1)
		if !tr.stalled || n > 1 {
			tr.remote.mu.Lock()
			f := tr.remote.files["b"]
			f.HeadRevisionID = "changed"
			tr.remote.files["b"] = f
			tr.remote.mu.Unlock()
		}
	}
	return bandwidthTransport{tr.remote}.RoundTrip(req)
}

func TestInitialMediaRevisionChange(t *testing.T) {
	for _, stalled := range []bool{false, true} {
		t.Run(fmt.Sprint(stalled), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				opts, registry := options(t)
				r := &remoteHTTP{files: map[string]drive.File{"root": tree().root}, data: map[string]string{}}
				for _, id := range []string{"a", "b", "c"} {
					r.put(id, id, "root", "value")
				}
				tr := &revisionTransport{remote: r, stalled: stalled}
				api := drive.NewClient(&http.Client{Transport: tr}, drive.ClientOptions{})
				result, err := testRun(t.Context(), opts, api, registry)
				if !errors.Is(err, errPendingRemoteChanged) || result.Downloaded != 1 {
					t.Fatalf("revision check: %+v %v", result, err)
				}
				want := int32(1)
				if stalled {
					want++
				}
				if tr.reads.Load() != want {
					t.Fatalf("metadata requests %d, want %d", tr.reads.Load(), want)
				}
				for _, id := range []string{"b", "c"} {
					if _, err := os.Stat(filepath.Join(opts.LocalDir, id)); !errors.Is(err, os.ErrNotExist) {
						t.Fatalf("published %s after change", id)
					}
				}
			})
		})
	}
}

func TestInitialMediaBudget(t *testing.T) {
	r := &remoteHTTP{files: map[string]drive.File{}, data: map[string]string{}}
	var ops []Operation
	for i := range 8 {
		id := fmt.Sprint(i)
		r.put(id, id, "root", "x")
		f := r.files[id]
		f.Size = maxBufferedFile
		ops = append(ops, Operation{Kind: OpDownload, Entry: Entry{Remote: f}})
	}
	q := &mediaQueue{ctx: t.Context(), client: drive.NewClient(&http.Client{Transport: bandwidthTransport{r}}, drive.ClientOptions{}), window: maxMediaWindow, pending: map[string]*mediaBuffer{}}
	q.fill(ops)
	q.workers.Wait()
	if q.buffered != 4<<20 || len(q.pending) != 4 {
		t.Fatalf("buffered %d bytes in %d files", q.buffered, len(q.pending))
	}
}

func TestInitialReadLookahead(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := &remoteHTTP{files: map[string]drive.File{"root": tree().root}, data: map[string]string{}}
		for i := range 64 {
			id := fmt.Sprintf("%02d", i)
			r.put(id, id, "root", "value")
		}
		d := &delayedMedia{remote: r}
		api := drive.NewClient(&http.Client{Transport: d}, drive.ClientOptions{})
		opts, registry := options(t)
		ctx, cancel := context.WithTimeout(t.Context(), 150*time.Millisecond)
		_, err := testRun(ctx, opts, api, registry)
		cancel()
		if err == nil || d.active.Load() != 0 || d.peak.Load() != defaultMediaWindow || r.downloads != defaultMediaWindow || d.metadata.Load() != verificationWindow {
			t.Fatalf("cancellation error=%v active=%d peak=%d media=%d metadata=%d", err, d.active.Load(), d.peak.Load(), r.downloads, d.metadata.Load())
		}
		d.metadata.Store(0)
		r.downloads = 0
		result, err := testRun(t.Context(), opts, api, registry)
		if err != nil || result.Downloaded != 64 || r.downloads != 64 || d.metadata.Load() != 64 {
			t.Fatalf("resumed %+v media=%d metadata=%d error=%v", result, r.downloads, d.metadata.Load(), err)
		}
	})
}

func TestInitialReadRefreshAfterStall(t *testing.T) {
	t.Run("media", func(t *testing.T) { checkInitialStall(t, false, 4, 2100*time.Millisecond) })
	t.Run("metadata", func(t *testing.T) { checkInitialStall(t, true, 7, 2200*time.Millisecond) })
}

func checkInitialStall(t *testing.T, metadata bool, want int32, duration time.Duration) {
	synctest.Test(t, func(t *testing.T) {
		r := &remoteHTTP{files: map[string]drive.File{"root": tree().root}, data: map[string]string{}}
		for _, id := range []string{"a", "b", "c", "d"} {
			r.put(id, id, "root", "value")
		}
		d := &delayedMedia{remote: r, stallFirst: true, stallMetadata: metadata}
		api := drive.NewClient(&http.Client{Transport: d}, drive.ClientOptions{})
		opts, registry := options(t)
		start := time.Now()
		result, err := testRun(t.Context(), opts, api, registry)
		elapsed := time.Since(start)
		if err != nil || result.Downloaded != 4 || r.downloads != 4 || d.metadata.Load() != want || elapsed != duration {
			t.Fatalf("after stall %+v media=%d metadata=%d elapsed=%v error=%v", result, r.downloads, d.metadata.Load(), elapsed, err)
		}
	})
}

func TestInitialReadCancelBehindStalledMedia(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := &remoteHTTP{files: map[string]drive.File{"root": tree().root}, data: map[string]string{}}
		for _, id := range []string{"a", "b", "c", "d"} {
			r.put(id, id, "root", "value")
		}
		d := &delayedMedia{remote: r, stallFirst: true}
		api := drive.NewClient(&http.Client{Transport: d}, drive.ClientOptions{})
		opts, registry := options(t)
		ctx, cancel := context.WithTimeout(t.Context(), 500*time.Millisecond)
		defer cancel()
		if _, err := testRun(ctx, opts, api, registry); err == nil || d.active.Load() != 0 || d.metadata.Load() != 0 || r.downloads != 3 {
			t.Fatalf("cancel: %v active=%d media=%d metadata=%d", err, d.active.Load(), r.downloads, d.metadata.Load())
		}
		d.stallFirst = false
		if result, err := testRun(t.Context(), opts, api, registry); err != nil || result.Downloaded != 4 {
			t.Fatalf("resume: %+v %v", result, err)
		}
	})
}
