package desktop

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/torfstack/grove/internal/auth"
	"github.com/torfstack/grove/internal/daemon"
	"github.com/torfstack/grove/internal/privatefs"
	"github.com/torfstack/grove/internal/syncengine"
	"golang.org/x/oauth2"
)

type accountTransport struct{ email string }

func (a *accountTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Method != "GET" || req.URL.Path != "/drive/v3/about" || req.URL.Query().Get("fields") != "user(emailAddress)" {
		return nil, errors.New("unexpected request")
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(fmt.Sprintf(`{"user":{"emailAddress":%q}}`, a.email)))}, nil
}

type accountFixture struct {
	*Setup
	managerFixture            *Systemd
	ctx                       context.Context
	saved                     record
	transport                 *accountTransport
	active, enabled, failStop bool
	clientPath                string
}

func connected(t *testing.T) *accountFixture {
	t.Helper()
	s, m, profile, req := desktopFixture(t)
	s.stateDir = filepath.Join(s.dir, "state")
	transport := &accountTransport{email: "first@example.invalid"}
	ctx := context.WithValue(t.Context(), oauth2.HTTPClient, &http.Client{Transport: transport})
	saved, err := s.readRecord()
	if err != nil {
		t.Fatal(err)
	}
	req.Destination = filepath.Join(t.TempDir(), "old")
	saved.Request = req
	if err := privatefs.WriteJSON(s.recordPath(), saved); err != nil {
		t.Fatal(err)
	}
	f := &accountFixture{s, m, ctx, saved, transport, true, true, false, filepath.Join(s.dir, "client.json")}
	m.command = func(_ context.Context, action string, args ...string) ([]byte, error) {
		if (action == "stop" || action == "disable") && (len(args) != 1 || args[0] != filepath.Base(m.unitPath)) {
			t.Fatal("command targeted another service")
		}
		switch action {
		case "show":
			state, pid, login := "inactive", 0, "disabled"
			if f.active {
				state, pid = "active", 11
			}
			if f.enabled {
				login = "enabled"
			}
			return fmt.Appendf(nil, "Id=%s\nLoadState=loaded\nFragmentPath=%s\nNeedDaemonReload=no\nUnitFileState=%s\nActiveState=%s\nMainPID=%d\n", filepath.Base(m.unitPath), m.unitPath, login, state, pid), nil
		case "stop":
			if f.failStop {
				return nil, errors.New("stop failed")
			}
			f.active = false
		case "disable":
			f.enabled = false
		default:
			return nil, errors.New("unexpected service command")
		}
		return nil, nil
	}
	if err = os.WriteFile(f.clientPath, []byte(`{"installed":{"client_id":"test","client_secret":"fixture"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	scope, _ := auth.Scope("read-only")
	save := auth.SaveRecord
	if os.Getenv("GROVE_ISOLATED_VAULT") == "1" {
		save = func(path string, r auth.Record) error { return auth.SaveNative(ctx, path, r) }
	}
	if err = save(s.token(saved), auth.Record{Version: 1, ClientID: "test", ClientSecretPath: f.clientPath, Scopes: []string{scope}, Token: &oauth2.Token{AccessToken: "fixture", RefreshToken: "fixture"}}); err != nil {
		t.Fatal(err)
	}
	if _, err = s.engine.Run(ctx, profileOptions(saved, s.token(saved))); err != nil {
		t.Fatal(err)
	}
	if profile != saved.ProfileDir || req.Destination != saved.Request.Destination {
		t.Fatal("unexpected setup")
	}
	return f
}

func TestAccountSwitch(t *testing.T) {
	f := connected(t)
	ctx := f.ctx
	account, err := f.Account(ctx)
	if err != nil || account.Email != f.transport.email {
		t.Fatalf("account lookup %v", err)
	}
	if err = f.Disconnect(ctx, account, true); err != nil {
		t.Fatal(err)
	}
	if f.active || f.enabled {
		t.Fatal("sync still running or enabled")
	}
	for _, p := range []string{f.token(f.saved), f.managerFixture.configPath} {
		if _, err = os.Stat(p); !errors.Is(err, os.ErrNotExist) {
			t.Fatal("connection still present")
		}
	}
	for _, p := range []string{filepath.Join(account.Destination, "A", "child"), filepath.Join(f.saved.ProfileDir, "state.json"), f.clientPath} {
		if _, err = os.Stat(p); err != nil {
			t.Fatal("lost retained data")
		}
	}
	next, err := f.readRecord()
	if err != nil || next.Generation == "" || f.token(next) == f.token(f.saved) || next.RegistryDir != f.saved.RegistryDir {
		t.Fatalf("connection not rotated %v", err)
	}
	if v := f.Status(ctx); v.Stage != "setup" || v.SignedIn || v.Draft != nil {
		t.Fatal("old setup survived")
	}
	if err = f.Retry(ctx); err == nil {
		t.Fatal("old profile resumed")
	}
	if err = f.SignIn(ctx, filepath.Join(f.dir, "missing"), false); err == nil {
		t.Fatal("failed sign-in accepted")
	}
	if v := f.Status(ctx); v.SignedIn || v.Stage != "setup" {
		t.Fatal("failed sign-in restored connection")
	}
	// A new grant must go through Google account selection and explicit setup.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"access_token":"new","token_type":"Bearer","refresh_token":"new"}`)
	}))
	defer server.Close()
	f.fileCredentials = os.Getenv("GROVE_ISOLATED_VAULT") != "1"
	f.auth.Flow = auth.Flow{HTTPClient: server.Client(), Endpoint: oauth2.Endpoint{AuthURL: server.URL, TokenURL: server.URL}, RequireBrowser: true, OpenBrowser: func(ctx context.Context, raw string) error {
		u, err := url.Parse(raw)
		if err != nil {
			return err
		}
		q := u.Query()
		if q.Get("prompt") != "consent select_account" {
			return errors.New("missing consent")
		}
		req, err := http.NewRequestWithContext(ctx, "GET", q.Get("redirect_uri")+"?"+url.Values{"state": {q.Get("state")}, "code": {"fixture"}}.Encode(), nil)
		if err != nil {
			return err
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return err
		}
		return resp.Body.Close()
	}}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if err = f.SignIn(canceled, f.clientPath, false); err == nil || f.Status(ctx).SignedIn {
		t.Fatal("canceled sign-in restored connection")
	}
	if err = f.SignIn(ctx, f.clientPath, false); err != nil {
		t.Fatal(err)
	}
	if v := f.Status(ctx); !v.SignedIn || v.Stage != "setup" || v.Draft != nil || v.Destination != "" {
		t.Fatal("expected fresh setup")
	}
	f.manager = &retryManager{calls: 1}
	req := Request{RootID: "my-drive", Destination: filepath.Join(account.Destination, "B")}
	if f.Start(ctx, req) == nil {
		t.Fatal("accepted old nested destination")
	}
	req.Destination = filepath.Join(t.TempDir(), "new")

	if err = f.Start(ctx, req); err != nil {
		t.Fatal(err)
	}
	current, err := f.readRecord()
	if err != nil || current.ProfileDir == f.saved.ProfileDir || current.ProfileDir != f.defaultProfile(next) {
		t.Fatal("reused old baseline")
	}
	summary, err := f.engine.InspectProfile(ctx, current.ProfileDir)
	if err != nil || summary.Binding.TokenFile != f.token(next) || summary.PopulationComplete {
		t.Fatalf("unexpected new profile %v", err)
	}
}

func TestDisconnectGuards(t *testing.T) {
	for _, scenario := range []string{"cancel", "stale", "busy", "foreign", "stop", "recovery", "token busy", "canceled context"} {
		t.Run(scenario, func(t *testing.T) {
			f := connected(t)
			ctx := f.ctx
			view, err := f.Account(ctx)
			if err != nil {
				t.Fatal(err)
			}
			switch scenario {
			case "stale":
				f.transport.email = "changed@example.invalid"
			case "busy", "token busy":
				path := filepath.Join(f.saved.ProfileDir, "settings.lock")
				if scenario == "token busy" {
					path = f.token(f.saved) + ".lock"
				}
				lease, err := privatefs.AcquireLease(path)
				if err != nil {
					t.Fatal(err)
				}
				defer func() { _ = lease.Close() }()
			case "foreign":
				f.managerFixture.verify = func(int, string, string, string) bool { return false }
			case "stop":
				f.failStop = true
			case "recovery":
				var state syncengine.State
				path := filepath.Join(f.saved.ProfileDir, "state.json")
				if err := privatefs.ReadJSON(path, &state); err != nil {
					t.Fatal(err)
				}
				state.PopulationComplete = false
				if err := privatefs.WriteJSON(path, state); err != nil {
					t.Fatal(err)
				}
			case "canceled context":
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			}
			if err = f.Disconnect(ctx, view, scenario != "cancel"); err == nil || !f.active || !f.enabled {
				t.Fatal("unsafe disconnect")
			}
			if _, err = auth.LoadRecord(f.token(f.saved)); err != nil {
				t.Fatal("lost token")
			}
		})
	}
}

func TestCompleteInterruptedDisconnect(t *testing.T) {
	f := connected(t)
	f.active = false
	f.enabled = false
	pending := f.saved
	pending.Complete = false
	pending.Disconnecting = true
	if err := privatefs.WriteJSON(f.recordPath(), pending); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(f.managerFixture.configPath); err != nil {
		t.Fatal(err)
	}
	if f.Status(f.ctx).Stage != "disconnect" || f.Retry(f.ctx) == nil || f.SignIn(f.ctx, f.clientPath, false) == nil {
		t.Fatal("unsafe retry")
	}
	if err := f.Disconnect(f.ctx, Account{}, true); err != nil {
		t.Fatal(err)
	}
	if view := f.Status(f.ctx); view.Stage != "setup" || view.SignedIn {
		t.Fatal("cleanup failed")
	}
}

type rootTransport struct{ id string }

func (r rootTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Method != "GET" || req.URL.Path != "/drive/v3/files/root" || req.Header.Get("Authorization") != "Bearer renewed" {
		return nil, errors.New("unexpected verification request")
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(fmt.Sprintf(`{"id":%q,"mimeType":"application/vnd.google-apps.folder","ownedByMe":true}`, r.id)))}, nil
}

func TestReauthorize(t *testing.T) {
	for _, scenario := range []string{"same", "wrong", "denied", "cancel", "missing identity", "insufficient scope", "two-way"} {
		t.Run(scenario, func(t *testing.T) {
			f := connected(t)
			f.saved.MyDriveID = "my-drive"
			if scenario == "missing identity" {
				f.saved.MyDriveID = ""
			}
			if err := privatefs.WriteJSON(f.recordPath(), f.saved); err != nil {
				t.Fatal(err)
			}
			root := "my-drive"
			if scenario == "wrong" {
				root = "another"
			}
			ctx := context.WithValue(t.Context(), oauth2.HTTPClient, &http.Client{Transport: rootTransport{root}})
			scope, _ := auth.Scope("read-only")
			if scenario == "two-way" || scenario == "insufficient scope" {
				cfg, _, err := f.managerFixture.settings(ctx, f.saved)
				if err != nil {
					t.Fatal(err)
				}
				cfg.Mode = daemon.ModeTwoWay
				if err := cfg.SaveDesktop(); err != nil {
					t.Fatal(err)
				}
				if scenario == "two-way" {
					scope, _ = auth.Scope("read-write")
				}
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = fmt.Fprintf(w, `{"access_token":"renewed","refresh_token":"new","token_type":"Bearer","scope":%q}`, scope)
			}))
			defer server.Close()
			f.auth.Flow = auth.Flow{HTTPClient: server.Client(), Endpoint: oauth2.Endpoint{AuthURL: server.URL, TokenURL: server.URL}, RequireBrowser: true, OpenBrowser: func(ctx context.Context, raw string) error {
				if scenario == "cancel" {
					return context.Canceled
				}
				u, err := url.Parse(raw)
				if err != nil {
					return err
				}
				q := u.Query()
				reply := url.Values{"state": {q.Get("state")}, "code": {"fixture"}}
				if scenario == "denied" {
					reply.Del("code")
					reply.Set("error", "access_denied")
				}
				req, err := http.NewRequestWithContext(ctx, "GET", q.Get("redirect_uri")+"?"+reply.Encode(), nil)
				if err != nil {
					return err
				}
				resp, err := http.DefaultClient.Do(req)
				if err != nil {
					return err
				}
				return resp.Body.Close()
			}}
			path := f.token(f.saved)
			read := func(p string) string {
				b, err := os.ReadFile(p)
				if err != nil {
					t.Fatal(err)
				}
				return string(b)
			}
			profile := filepath.Join(f.saved.ProfileDir, "state.json")
			before, state := read(path), read(profile)
			err := f.Change(ctx, Change{Action: "reauthorize"})
			success := scenario == "same" || scenario == "two-way"
			if (err == nil) != success {
				t.Fatalf("unexpected result: %v", err)
			}
			if !success {
				prior, loadErr := auth.LoadRecord(path)
				if loadErr != nil || prior.Token.AccessToken != "fixture" {
					t.Fatal("failed sign-in lost the existing credential")
				}
			}
			if !success && read(path) != before {
				t.Fatal("prior credentials changed")
			}
			if success {
				granted, err := auth.LoadRecord(path)
				if err != nil || granted.Token.AccessToken != "renewed" || granted.Scopes[0] != scope {
					t.Fatal("incorrect grant")
				}
			}
			if read(profile) != state || !f.active {
				t.Fatal("profile or service changed")
			}
			if files, err := filepath.Glob(filepath.Join(f.dir, "consent-*")); err != nil || len(files) != 0 {
				t.Fatal("temporary grant remains")
			}
		})
	}
}

func TestSetupRefusesReplacingCompletedProfile(t *testing.T) {
	f := connected(t)
	if err := f.Start(f.ctx, Request{Destination: "relative"}); err == nil || err.Error() != "setup already exists; continue it from status" {
		t.Fatal("unexpected setup guard", err)
	}
	if err := os.WriteFile(f.managerFixture.configPath, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	status := f.Status(f.ctx)
	if status.Stage != "error" || status.Destination != f.saved.Request.Destination || status.CanEdit || status.Message != "cannot verify desktop configuration" {
		t.Fatalf("unverified settings: %q %q", status.Stage, status.Message)
	}
}

func TestSettingsRejectStaleConnection(t *testing.T) {
	f := connected(t)
	before, err := os.ReadFile(f.managerFixture.configPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Change(f.ctx, Change{Action: "pause", expectedConnection: "stale"}); err == nil || err.Error() != "desktop account changed" {
		t.Fatal("stale pause accepted", err)
	}
	after, err := os.ReadFile(f.managerFixture.configPath)
	if err != nil || string(before) != string(after) {
		t.Fatal("configuration changed")
	}
}

func TestDisconnectRechecksServiceAfterReview(t *testing.T) {
	for _, scenario := range []string{"unavailable", "new owner"} {
		t.Run(scenario, func(t *testing.T) {
			f := connected(t)
			view, err := f.Account(f.ctx)
			if err != nil {
				t.Fatal(err)
			}
			manager := f.managerFixture
			command := manager.command
			shows := 0
			manager.command = func(ctx context.Context, action string, args ...string) ([]byte, error) {
				if action != "show" {
					t.Fatalf("unexpected %s", action)
				}
				shows++
				if shows == 2 {
					if scenario == "unavailable" {
						return nil, errors.New("manager unavailable")
					}
					manager.verify = func(int, string, string, string) bool { return false }
				}
				return command(ctx, action, args...)
			}
			if err := f.Disconnect(f.ctx, view, true); err == nil || shows != 2 || !f.enabled || !f.active {
				t.Fatalf("unsafe disconnect: %v", err)
			}
			manager.command = command
			manager.verify = func(int, string, string, string) bool { return true }
			if err := f.Disconnect(f.ctx, view, true); err != nil {
				t.Fatalf("retry after restoring ownership: %v", err)
			}
		})
	}
}
