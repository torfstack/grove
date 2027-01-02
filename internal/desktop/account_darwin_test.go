package desktop

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/torfstack/grove/internal/auth"
	"github.com/torfstack/grove/internal/daemon"
	"github.com/torfstack/grove/internal/privatefs"
	"github.com/torfstack/grove/internal/syncengine"
	"golang.org/x/oauth2"
)

func macGrant(t *testing.T, s *Setup, email string) context.Context {
	t.Helper()
	saved, err := s.readRecord()
	if err != nil {
		t.Fatal(err)
	}
	client := filepath.Join(s.dir, "fixture-client.json")
	if err := privatefs.WriteJSON(client, map[string]any{"installed": map[string]string{"client_id": "test", "client_secret": "fixture"}}); err != nil {
		t.Fatal(err)
	}
	scope, _ := auth.Scope("read-only")
	r := auth.Record{Version: 1, ClientID: "test", ClientSecretPath: client, Scopes: []string{scope}, Token: &oauth2.Token{AccessToken: "fixture-" + email, RefreshToken: "fixture"}}
	if err := auth.SaveRecord(s.token(saved), r); err != nil {
		t.Fatal(err)
	}
	return context.WithValue(t.Context(), oauth2.HTTPClient, &http.Client{Transport: &accountTransport{email: email, expected: r.Token.AccessToken}})
}

func macConnected(t *testing.T, s *Setup, req Request, email string) (context.Context, record, Account) {
	t.Helper()
	ctx := macGrant(t, s, email)
	m := s.manager.(*launchManager)
	if err := s.Start(ctx, req); !errors.Is(err, ErrManualLoad) {
		t.Fatal(err)
	}
	saved, err := s.readRecord()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.engine.Run(ctx, profileOptions(saved, s.token(saved))); err != nil {
		t.Fatal(err)
	}
	s.manager = loadedFixture{m}
	if err := s.Retry(ctx); err != nil {
		t.Fatal(err)
	}
	s.manager = m
	saved, err = s.readRecord()
	if err != nil {
		t.Fatal(err)
	}
	a, err := s.Account(ctx)
	if err != nil || a.Email != email {
		t.Fatal("account lookup", err)
	}
	return ctx, saved, a
}

func TestMacDisconnectReconnectReset(t *testing.T) {
	s, m, req := macFixture(t)
	req.AtLogin = true
	ctx, first, a := macConnected(t, s, req, "one@example.invalid")
	if s.Disconnect(ctx, a, false) == nil {
		t.Fatal("unconfirmed removal")
	}
	if err := s.Disconnect(ctx, a, true); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{m.plist, m.login, m.config, s.token(first)} {
		if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
			t.Fatal("service or credential remains")
		}
	}
	if _, err := os.Stat(filepath.Join(req.Destination, "A", "child")); err != nil {
		t.Fatal(err)
	}
	binding := syncengine.Binding{LocalDir: req.Destination, RemoteRoot: req.RootID, TokenFile: s.token(first)}
	if !syncengine.HasRegisteredBinding(first.ProfileDir, first.RegistryDir, binding) {
		t.Fatal("disconnect lost history")
	}
	req.Destination += "-new"
	ctx, next, b := macConnected(t, s, req, "two@example.invalid")
	if next.ProfileDir == first.ProfileDir || s.token(next) == s.token(first) || next.RegistryDir != first.RegistryDir || a.ConnectionKey == b.ConnectionKey {
		t.Fatal("reused old connection")
	}
	if s.Reset(ctx, a, true) == nil || s.Disconnect(ctx, a, true) == nil {
		t.Fatal("stale review")
	}
	if err := s.Reset(ctx, b, true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(req.Destination, "A", "child")); err != nil {
		t.Fatal(err)
	}
	if got := s.Status(ctx); got.Stage != "setup" || got.SignedIn {
		t.Fatal("reset did not return to setup")
	}
	if !syncengine.HasRegisteredBinding(first.ProfileDir, first.RegistryDir, binding) {
		t.Fatal("reset removed previous connection")
	}
	blank, err := s.readRecord()
	if err != nil {
		t.Fatal(err)
	}
	fresh := profileOptions(next, s.token(blank))
	fresh.ProfileDir = s.defaultProfile(blank)
	if err := s.engine.PrepareDownload(ctx, fresh); err == nil {
		t.Fatal("reused nonempty folder")
	}
	if err := os.Rename(req.Destination, req.Destination+".kept"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(req.Destination, 0700); err != nil {
		t.Fatal(err)
	}
	if err := s.engine.PrepareDownload(ctx, fresh); err != nil {
		t.Fatal(err)
	}
}

func TestMacRemovalRecovery(t *testing.T) {
	for _, reset := range []bool{false, true} {
		stage := "disconnect"
		if reset {
			stage = "reset"
		}
		t.Run(stage, func(t *testing.T) {
			s, m, req := macFixture(t)
			ctx, saved, a := macConnected(t, s, req, "one@example.invalid")
			remove := s.Disconnect
			if reset {
				remove = s.Reset
			}
			if err := os.WriteFile(m.plist, []byte("foreign"), 0600); err != nil {
				t.Fatal(err)
			}
			if remove(ctx, a, true) == nil {
				t.Fatal("accepted foreign job")
			}
			if err := os.WriteFile(m.plist, m.content, 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(s.token(saved), []byte("{"), 0600); err != nil {
				t.Fatal(err)
			}
			a.Email = ""
			if remove(ctx, a, true) == nil || s.Status(ctx).Stage != stage {
				t.Fatal("missing durable cleanup intent")
			}
			if err := privatefs.WriteJSON(s.token(saved), struct{}{}); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(m.config, []byte("foreign"), 0600); err != nil {
				t.Fatal(err)
			}
			if remove(ctx, a, true) == nil {
				t.Fatal("accepted replacement configuration")
			}
			if data, err := os.ReadFile(m.config); err != nil || string(data) != "foreign" {
				t.Fatal("deleted replacement")
			}
			if err := os.Remove(m.config); err != nil {
				t.Fatal(err)
			}
			lease, err := privatefs.AcquireLease(filepath.Join(saved.ProfileDir, "daemon.lock"))
			if err != nil {
				t.Fatal(err)
			}
			if remove(ctx, a, true) == nil {
				t.Fatal("ignored new daemon owner")
			}
			if err := lease.Close(); err != nil {
				t.Fatal(err)
			}
			if !reset {
				a = Account{}
			}
			if err := remove(ctx, a, true); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(filepath.Join(req.Destination, "A", "child")); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestConcurrentMacSync(t *testing.T) {
	first, m, req := macFixture(t)
	home := filepath.Dir(filepath.Dir(filepath.Dir(m.root)))
	second, err := newMacAccount(home, m.binary, m.instance+"2", first.auth, first.engine)
	if err != nil {
		t.Fatal(err)
	}
	review, one, a := macConnected(t, first, req, "one@example.invalid")
	req.Destination += "-second"
	_, two, _ := macConnected(t, second, req, "two@example.invalid")
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	var workers sync.WaitGroup
	defer func() { cancel(); workers.Wait() }()
	started := make(chan string, 2)
	release := make(chan struct{})
	finished := make(chan error, 2)
	for setup, saved := range map[*Setup]record{first: one, second: two} {
		run := func(ctx context.Context, dir string, binding syncengine.Binding, twoWay bool) (syncengine.Result, error) {
			if dir != saved.ProfileDir || binding.TokenFile != setup.token(saved) || binding.LocalDir != saved.Request.Destination {
				return syncengine.Result{}, errors.New("crossed account binding")
			}
			started <- dir
			select {
			case <-release:
			case <-ctx.Done():
				return syncengine.Result{}, ctx.Err()
			}
			result, err := setup.engine.RunExisting(ctx, dir, binding, twoWay)
			finished <- err
			return result, err
		}
		workers.Go(func() {
			if err := daemon.Run(ctx, setup.manager.(*launchManager).config, daemon.Dependencies{RunExisting: run}); err != nil {
				t.Error(err)
			}
		})
	}
	active := map[string]bool{}
	for range 2 {
		select {
		case dir := <-started:
			active[dir] = true
		case <-ctx.Done():
			t.Fatal("accounts did not sync concurrently")
		}
	}
	if !active[one.ProfileDir] || !active[two.ProfileDir] {
		t.Fatal("missing account")
	}
	if first.Disconnect(review, a, true) == nil || first.Reset(review, a, true) == nil {
		t.Fatal("removed a busy account")
	}
	close(release)
	for range 2 {
		select {
		case err := <-finished:
			if err != nil {
				t.Fatal(err)
			}
		case <-ctx.Done():
			t.Fatal("sync timed out")
		}
	}
}
