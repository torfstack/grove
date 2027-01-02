package desktop

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/torfstack/grove/internal/auth"
	"github.com/torfstack/grove/internal/daemon"
	"github.com/torfstack/grove/internal/drive"
	"github.com/torfstack/grove/internal/privatefs"
	"golang.org/x/oauth2"
)

type simulatedMacDrive struct {
	drive.SyncMutationAPI
	incomplete *atomic.Bool
}

func (simulatedMacDrive) Get(ctx context.Context, id string) (drive.File, error) {
	return (&setupDrive{}).Get(ctx, id)
}
func (d simulatedMacDrive) List(ctx context.Context, q, token string) (drive.Page, error) {
	return (&setupDrive{incomplete: d.incomplete.Load()}).List(ctx, q, token)
}

type loadedFixture struct{ *launchManager }

func (loadedFixture) State(context.Context, string, string, daemon.Mode) (string, error) {
	return "active", nil
}
func (loadedFixture) Ensure(context.Context, string, string, daemon.Mode, bool) error { return nil }

func TestMacSyncControls(t *testing.T) {
	for _, twoWay := range []bool{false, true} {
		t.Run(fmt.Sprintf("two-way=%t", twoWay), func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
			defer cancel()
			s, m, req := preparedMacSync(t, ctx, twoWay)
			view := s.Status(ctx)
			if view.Stage != "ready" || view.TwoWay != twoWay || view.ConnectionKey == "" {
				t.Fatal("missing prepared connection")
			}
			key := view.ConnectionKey
			if err := s.ChangeForConnection(ctx, "stale", Change{Action: "pause"}); err == nil {
				t.Fatal("accepted stale connection")
			}
			if !twoWay && s.ChangeForConnection(ctx, key, Change{Action: "watch-on"}) == nil {
				t.Fatal("watch enabled for download-only")
			}
			for _, action := range []string{"download", "two-way"} {
				if err := s.ChangeForConnection(ctx, key, Change{Action: action}); err == nil {
					t.Fatalf("accepted %s", action)
				}
			}
			change := func(action string) {
				t.Helper()
				if err := s.ChangeForConnection(ctx, key, Change{Action: action, Seconds: 900}); err != nil {
					t.Fatal(action, err)
				}
			}
			change("login-on")
			if !s.Status(ctx).AtLogin {
				t.Fatal("missing login preference")
			}
			change("login-off")
			if s.Status(ctx).AtLogin {
				t.Fatal("login remains enabled")
			}
			change("interval")
			change("pause")
			cfg, err := daemon.LoadConfig(m.config)
			if err != nil || !cfg.Paused || cfg.Interval != 15*time.Minute {
				t.Fatal("invalid configuration", err)
			}
			var incomplete atomic.Bool
			engine := s.engine
			engine.OpenAPI = func(context.Context, string, string) (drive.API, func() error, error) {
				return simulatedMacDrive{incomplete: &incomplete}, func() error { return nil }, nil
			}
			engine.RegistryDir = cfg.RegistryDir
			engine.RecordActivity = true
			engine.SharedAccess = true
			done := make(chan error, 1)
			go func() { done <- daemon.Run(ctx, m.config, daemon.Dependencies{RunExisting: engine.RunExisting}) }()
			defer func() {
				cancel()
				if err := <-done; err != nil {
					t.Error(err)
				}
			}()
			wait := func(phase string, id uint64, outcome string) {
				t.Helper()
				for {
					last, err := daemon.LoadRecord(cfg.ProfileDir)
					if err != nil {
						t.Fatal(err)
					}
					if last != nil && last.Phase == phase && last.RequestID == id {
						if outcome != "" && last.Outcome != outcome {
							t.Fatal(last.Outcome, last.Reason)
						}
						return
					}
					select {
					case <-ctx.Done():
						t.Fatalf("timeout waiting for %s", phase)
					case <-time.After(30 * time.Millisecond):
					}
				}
			}
			wait("paused", 0, "")
			change("resume")
			wait("waiting", 1, "completed")
			if _, err := os.Stat(filepath.Join(req.Destination, "A", "child")); err != nil {
				t.Fatal(err)
			}
			change("sync")
			wait("waiting", 2, "completed")
			incomplete.Store(true)
			change("sync")
			wait("waiting", 3, "failed")
			if _, err := os.Stat(filepath.Join(req.Destination, "A", "child")); err != nil {
				t.Fatal("incomplete scan lost selected folder", err)
			}
			incomplete.Store(false)
			change("sync")
			wait("waiting", 4, "completed")
			change("pause")
			wait("paused", 4, "")
			if !s.Status(ctx).Paused {
				t.Fatal("lost paused status")
			}
		})
	}
}

func preparedMacSync(t *testing.T, ctx context.Context, twoWay bool) (*Setup, *launchManager, Request) {
	t.Helper()
	s, m, req := macFixture(t)

	req.TwoWay = twoWay
	if twoWay {
		scope, _ := auth.Scope("read-write")
		token := auth.Record{Version: 1, ClientID: "test", ClientSecretPath: filepath.Join(s.dir, "client"), Scopes: []string{scope}, Token: &oauth2.Token{AccessToken: "test", RefreshToken: "test"}}
		if err := privatefs.WriteJSON(s.token(record{}), token); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Start(ctx, req); !errors.Is(err, ErrManualLoad) {
		t.Fatal(err)
	}
	s.manager = loadedFixture{m}
	if err := s.Retry(ctx); err != nil {
		t.Fatal(err)
	}
	return s, m, req
}
