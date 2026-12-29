package live

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/torfstack/grove/internal/auth"
	"github.com/torfstack/grove/internal/drive"
	"github.com/torfstack/grove/internal/fixture"
	"github.com/torfstack/grove/internal/syncengine"
)

const performanceFiles = 101

type requestCounts struct {
	base                                       http.RoundTripper
	lists, metadata, media                     atomic.Int64
	listTime, metadataTime, mediaTime          atomic.Int64
	metadataRetries, mediaRetries, listRetries atomic.Int64
	maxMetadata, maxMedia                      atomic.Int64
}

func (c *requestCounts) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Method != http.MethodGet {
		return nil, errors.New("unexpected write during download measurement")
	}
	start := time.Now()
	var elapsed, retries, slowest *atomic.Int64
	switch {
	case req.URL.Query().Get("alt") == "media":
		c.media.Add(1)
		elapsed, retries, slowest = &c.mediaTime, &c.mediaRetries, &c.maxMedia
	case req.URL.Path == "/drive/v3/files":
		c.lists.Add(1)
		elapsed, retries = &c.listTime, &c.listRetries
	default:
		c.metadata.Add(1)
		elapsed, retries, slowest = &c.metadataTime, &c.metadataRetries, &c.maxMetadata
	}
	resp, err := c.base.RoundTrip(req)
	duration := int64(time.Since(start))
	elapsed.Add(duration)
	if slowest != nil {
		for prev := slowest.Load(); duration > prev && !slowest.CompareAndSwap(prev, duration); prev = slowest.Load() {
		}
	}
	// On successful runs every transient response consumed one Drive retry.
	if resp != nil && (resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500) {
		retries.Add(1)
	}
	return resp, err
}

// The flat initial fixture has one root lookup and one mandatory check per download.
func (c *requestCounts) initialRefreshes(files int) int64 {
	return c.metadata.Load() - c.metadataRetries.Load() - 1 - int64(files)
}

func performanceManifest(t *testing.T, base string, changed bool) fixture.Verified {
	t.Helper()
	entries := []fixture.Entry{{ID: "root", Name: "grove-performance", Kind: "folder"}}
	for i := range performanceFiles {
		name := fmt.Sprintf("item-%03d", i)
		payload := name
		if changed && i == 0 {
			payload += "-updated"
		}
		data := fmt.Appendf(nil, "%-1024s", payload)
		if !changed || i == 0 {
			if err := os.WriteFile(filepath.Join(base, payload), data, 0600); err != nil {
				t.Fatal("cannot prepare fixture payload")
			}
		}
		entries = append(entries, fixture.Entry{ID: name, Parent: "root", Name: name, Kind: "file", Payload: payload, Size: int64(len(data)), SHA256: fmt.Sprintf("%x", sha256.Sum256(data))})
	}
	return fixture.Verified{Manifest: fixture.Manifest{Version: 1, Entries: entries}, BaseDir: base}
}

func measureDownload(t *testing.T, ctx context.Context, opts syncengine.Options, manifest fixture.Verified, phase string, want int) {
	t.Helper()
	counts := &requestCounts{}
	service := syncengine.Service{RegistryDir: filepath.Join(filepath.Dir(opts.ProfileDir), "registry"), OpenAPI: func(ctx context.Context, token, access string) (drive.API, func() error, error) {
		session, err := auth.OpenSession(ctx, token, access)
		if err != nil {
			return nil, nil, err
		}
		client := *session.HTTPClient
		counts.base = client.Transport
		client.Transport = counts
		return drive.NewClient(&client, drive.ClientOptions{}), session.Close, nil
	}}
	start := time.Now()
	result, err := service.Run(ctx, opts)
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("%s sync failed: %v", phase, err)
	}
	lists, metadata, media := counts.lists.Load(), counts.metadata.Load(), counts.media.Load()
	t.Logf("%s elapsed=%v requests=%d lists=%d metadata=%d media=%d", phase, elapsed.Round(time.Millisecond), lists+metadata+media, lists, metadata, media)
	t.Logf("%s summed time to headers list=%v metadata=%v media=%v", phase, time.Duration(counts.listTime.Load()).Round(time.Millisecond), time.Duration(counts.metadataTime.Load()).Round(time.Millisecond), time.Duration(counts.mediaTime.Load()).Round(time.Millisecond))
	t.Logf("%s retries list=%d metadata=%d media=%d slowestMetadata=%v slowestMedia=%v", phase, counts.listRetries.Load(), counts.metadataRetries.Load(), counts.mediaRetries.Load(), time.Duration(counts.maxMetadata.Load()).Round(time.Millisecond), time.Duration(counts.maxMedia.Load()).Round(time.Millisecond))
	if want == performanceFiles {
		refreshes := counts.initialRefreshes(want)
		if refreshes < 0 {
			t.Fatal("missing initial metadata checks")
		}
		t.Logf("%s verification refreshes=%d", phase, refreshes)
	}
	if result.Downloaded != want || lists < 2 || media < int64(want) || (want == 0 && media != 0) {
		t.Fatalf("unexpected %s transfers or pagination", phase)
	}
	if _, err := fixture.VerifyLocal(ctx, manifest, opts.LocalDir); err != nil {
		t.Fatal(err)
	}
}

func TestDrivePerformanceLive(t *testing.T) {
	if os.Getenv("GROVE_PERFORMANCE_LIVE_TEST") != "1" {
		t.Skip("requires explicit live performance gate")
	}
	cfg := testConfig(t)
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Minute)
	defer cancel()
	base, runDir := privateFixture(t, cfg, "performance-")
	initial := performanceManifest(t, base, false)
	target := performanceManifest(t, base, true)
	var run fixture.Run
	err := fixtureAPI(ctx, cfg.Token, runDir, "read-write", func(api drive.API) error {
		if _, err := api.Get(ctx, "root"); err != nil {
			return err
		}
		var err error
		run, err = fixture.Seed(ctx, api, initial, runDir)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Log("seeded 101 files")
	opts := syncengine.Options{ProfileDir: filepath.Join(base, "profile"), LocalDir: filepath.Join(base, "local"), TokenFile: cfg.Token}
	for _, object := range run.Objects {
		if object.LogicalID == "root" {
			opts.RemoteRoot = object.RemoteID
		}
	}
	if opts.RemoteRoot == "" {
		t.Fatal("missing fixture root")
	}
	if os.Getenv("GROVE_PERFORMANCE_SWEEP") == "1" {
		for _, window := range []int{4, 8, 16, 32} {
			trial := opts
			trial.InitialReadWindow = window
			name := fmt.Sprintf("window-%d", window)
			trial.ProfileDir = filepath.Join(base, name, "profile")
			trial.LocalDir = filepath.Join(base, name, "local")
			if err := os.Mkdir(filepath.Dir(trial.LocalDir), 0700); err != nil {
				t.Fatal("cannot prepare trial")
			}
			measureDownload(t, ctx, trial, initial, name, performanceFiles)
		}
	}
	measureDownload(t, ctx, opts, initial, "initial", performanceFiles)
	err = fixtureAPI(ctx, cfg.Token, runDir, "read-write", func(api drive.API) error {
		mutation, ok := api.(drive.MutationAPI)
		if !ok {
			return errors.New("fixture mutation unavailable")
		}
		return fixture.ApplyChanges(ctx, mutation, runDir, target)
	})
	if err != nil {
		t.Fatal(err)
	}
	measureDownload(t, ctx, opts, target, "one-file", 1)
	for range 3 {
		measureDownload(t, ctx, opts, target, "idle", 0)
	}
}

func privateFixture(t *testing.T, cfg config, prefix string) (string, string) {
	t.Helper()
	if err := os.MkdirAll(cfg.Runs, 0700); err != nil {
		t.Fatal("cannot create private runs directory")
	}
	base, err := os.MkdirTemp(cfg.Runs, prefix)
	if err != nil {
		t.Fatal("cannot create private run")
	}
	runDir := filepath.Join(base, "fixture")
	t.Cleanup(func() {
		if _, err := os.Stat(filepath.Join(runDir, "run.json")); err == nil {
			cleanup, stop := context.WithTimeout(context.Background(), 8*time.Minute)
			defer stop()
			if err := fixtureAPI(cleanup, cfg.Token, runDir, "read-write", func(api drive.API) error { return fixture.Cleanup(cleanup, api, runDir) }); err != nil {
				t.Errorf("cleanup failed, retained private run at %s: %v", runDir, err)
				return
			}
			t.Log("fixture cleanup complete")
		} else if !errors.Is(err, os.ErrNotExist) {
			t.Errorf("cannot inspect private run at %s", runDir)
			return
		}
		if err := os.RemoveAll(base); err != nil {
			t.Error("could not remove private run")
		}
	})
	return base, runDir
}
