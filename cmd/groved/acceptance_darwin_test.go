package main

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/torfstack/grove/internal/daemon"
	"github.com/torfstack/grove/internal/drive"
	"github.com/torfstack/grove/internal/syncengine"
)

type offlineTransport struct{}

func (offlineTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, &net.OpError{Op: "dial", Net: "tcp", Err: syscall.ENETDOWN}
}

func failedMacService(t *testing.T, f *processFixture, status int) syncengine.Service {
	t.Helper()
	if status == 0 {
		service := f.service
		service.OpenAPI = func(context.Context, string, string) (drive.API, func() error, error) {
			return drive.NewClient(&http.Client{Transport: offlineTransport{}}, drive.ClientOptions{BaseURL: f.url}), func() error { return nil }, nil
		}
		return service
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"error":{"errors":[{"reason":"insufficientFilePermissions"}]}}`))
	}))
	t.Cleanup(server.Close)
	return processService(server.URL, f.service.RegistryDir)
}

func TestMacDesktopRecovery(t *testing.T) {
	for _, tc := range []struct {
		name, reason string
		status       int
	}{
		{"offline", "connection_failed", 0},
		{"revoked", "authentication_required", http.StatusUnauthorized},
		{"forbidden", "drive_permission_denied", http.StatusForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newProcessFixture(t)
			cfg, err := daemon.LoadConfig(f.config)
			if err != nil {
				t.Fatal(err)
			}
			cfg.Desktop, cfg.RegistryDir = true, f.service.RegistryDir
			if err := cfg.SaveDesktop(); err != nil {
				t.Fatal(err)
			}
			failed := failedMacService(t, f, tc.status)
			f.remote.mu.Lock()
			f.remote.data, f.remote.version = "restored", "2"
			f.remote.mu.Unlock()
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			attempts := 0
			err = daemon.Run(ctx, f.config, daemon.Dependencies{
				InspectProfile: f.service.InspectProfile,
				RunExisting: func(ctx context.Context, profile string, b syncengine.Binding, twoWay bool) (syncengine.Result, error) {
					attempts++
					if attempts == 1 {
						return failed.RunExisting(ctx, profile, b, twoWay)
					}
					return f.service.RunExisting(ctx, profile, b, twoWay)
				},
				SaveRecord: func(path string, r daemon.Record) error {
					if r.Phase == "waiting" {
						data, err := os.ReadFile(filepath.Join(f.opts.LocalDir, "a"))
						if err != nil {
							return err
						}
						if attempts == 1 {
							if r.Outcome != "failed" || r.Reason != tc.reason || string(data) != "base" {
								t.Fatalf("first attempt: %s %s, baseline preserved=%t", r.Outcome, r.Reason, string(data) == "base")
							}
						} else {
							if r.Outcome != "completed" || r.Reason != "" || string(data) != "restored" {
								t.Fatal("did not recover", r.Outcome, r.Reason)
							}
							cancel()
						}
					}
					return daemon.SaveRecord(path, r)
				},
			})
			if err != nil || attempts != 2 || !errors.Is(ctx.Err(), context.Canceled) {
				t.Fatal("unexpected attempts", attempts, err)
			}
		})
	}
}

func TestMacLocalAccessRestored(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("requires an unprivileged user")
	}
	f := newProcessFixture(t)
	path := filepath.Join(f.opts.LocalDir, "a")
	f.remote.mu.Lock()
	f.remote.data, f.remote.version = "after access restored", "2"
	f.remote.mu.Unlock()
	if err := os.Chmod(path, 0); err != nil {
		t.Fatal(err)
	}
	_, blocked := f.service.RunExisting(t.Context(), f.opts.ProfileDir, f.binding, false)
	if err := os.Chmod(path, 0600); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(path); err != nil || blocked == nil || string(data) != "base" {
		t.Fatal("did not preserve inaccessible file", err)
	}
	if _, err := f.service.RunExisting(t.Context(), f.opts.ProfileDir, f.binding, false); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "after access restored" {
		t.Fatal("failed to resume", err)
	}
}
