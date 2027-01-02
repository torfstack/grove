//go:build (linux || darwin) && grove_desktop && !grove_preview

package main

import (
	"context"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/torfstack/grove/internal/auth"
	"github.com/torfstack/grove/internal/desktop"
	"github.com/torfstack/grove/internal/syncengine"
	"golang.org/x/oauth2/google"
)

func TestConfiguredClient(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "client.json")
	if configuredClient("", path) != "" {
		t.Fatal("expected file picker for an unconfigured build")
	}
	if err := os.WriteFile(path, []byte(`{"installed":{"client_id":"test","client_secret":"fixture"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	if configuredClient("", path) != path || configuredClient("/override", path) != "/override" {
		t.Fatal("wrong client precedence")
	}
	for _, invalid := range []string{"", dir, "relative.json", filepath.Join(dir, "missing")} {
		d := Desktop{clientPath: invalid}
		if ok, err := d.SignIn(t.Context(), false, false); ok || err == nil {
			t.Fatal("accepted invalid configured path")
		}
	}
	for _, access := range []string{"read-only", "read-write"} {
		t.Run(access, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			scope, _ := auth.Scope(access)
			opened := false
			flow := auth.Flow{Endpoint: google.Endpoint, RequireBrowser: true, OpenBrowser: func(_ context.Context, raw string) error {
				defer cancel()
				u, err := url.Parse(raw)
				if err != nil {
					return errors.New("bad authorization request")
				}
				q := u.Query()
				opened = u.Host == "accounts.google.com" && q.Get("client_id") == "test" &&
					q.Get("scope") == scope && q.Get("state") != "" && q.Get("code_challenge_method") == "S256" &&
					q.Get("code_challenge") != "" && !q.Has("client_secret")
				return nil
			}}
			config := filepath.Join(t.TempDir(), "config")
			setup, err := desktop.New(config, t.TempDir(), auth.Service{Flow: flow}, syncengine.Service{}, nil)
			if err != nil {
				t.Fatal(err)
			}
			d := Desktop{setup: setup, clientPath: configuredClient("", path)}
			if !d.Status(ctx).HasGoogleClient {
				t.Fatal("configured sign-in unavailable")
			}
			ok, err := d.SignIn(ctx, access == "read-write", false)
			if ok || !errors.Is(err, context.Canceled) || !opened {
				t.Fatal("unexpected authorization request or cancellation")
			}
			if _, err := os.Stat(filepath.Join(config, "token.json")); !os.IsNotExist(err) {
				t.Fatal("canceled sign-in left a token")
			}
		})
	}
}
