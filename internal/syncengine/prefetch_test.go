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
	remote       *remoteHTTP
	active, peak atomic.Int32
}

func (d *delayedMedia) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Query().Get("alt") == "media" {
		n := d.active.Add(1)
		defer d.active.Add(-1)
		for previous := d.peak.Load(); n > previous && !d.peak.CompareAndSwap(previous, n); previous = d.peak.Load() {
		}
		select {
		case <-time.After(100 * time.Millisecond):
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
				t.Logf("8 media requests, peak %d, simulated time %v", d.peak.Load(), elapsed)
				if parallel && (d.peak.Load() != 4 || elapsed != 200*time.Millisecond) || !parallel && elapsed != 800*time.Millisecond {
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
		r := &remoteHTTP{files: map[string]drive.File{"root": tree().root}, data: map[string]string{}}
		for _, id := range []string{"a", "b", "c", "d", "e"} {
			r.put(id, id, "root", "value")
		}
		d := &delayedMedia{remote: r}
		api := drive.NewClient(&http.Client{Transport: d}, drive.ClientOptions{})
		ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
		defer cancel()
		if _, err := testRun(ctx, opts, api, registry); err == nil || d.active.Load() != 0 || d.peak.Load() != 4 {
			t.Fatalf("cancellation: %v active %d peak %d", err, d.active.Load(), d.peak.Load())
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
