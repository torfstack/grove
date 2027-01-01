package desktop

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/torfstack/grove/internal/auth"
	"github.com/torfstack/grove/internal/daemon"
	"github.com/torfstack/grove/internal/drive"
	"github.com/torfstack/grove/internal/privatefs"
	"github.com/torfstack/grove/internal/syncengine"
	"golang.org/x/oauth2"
)

const unitName = "groved@desktop.service"

func TestSystemdSetupRetryAndLogin(t *testing.T) {
	for _, atLogin := range []bool{false, true} {
		t.Run(fmt.Sprint(atLogin), func(t *testing.T) {
			dir := t.TempDir()
			binary := filepath.Join(dir, "groved")
			if err := os.WriteFile(binary, []byte("#!/bin/sh\nexit 0\n"), 0700); err != nil {
				t.Fatal(err)
			}
			manager, err := NewSystemd(dir, binary)
			if err != nil {
				t.Fatal(err)
			}
			owns, loseOnLoginChange := true, false
			manager.verify = func(int, string, string, string) bool { return owns }
			var events []string
			loaded, active := false, false
			enabled := !atLogin
			failStart := true
			manager.unitPaths = func(context.Context) ([]string, error) { return []string{filepath.Dir(manager.unitPath)}, nil }
			manager.command = func(_ context.Context, action string, _ ...string) ([]byte, error) {
				if action != "show" {
					events = append(events, action)
				}
				switch action {
				case "show":
					if !loaded {
						return []byte("LoadState=not-found\n"), nil
					}
					states := map[bool]string{true: "enabled", false: "disabled"}
					activity := map[bool]string{true: "active", false: "inactive"}
					return fmt.Appendf(nil, "Id=%s\nLoadState=loaded\nFragmentPath=%s\nDropInPaths=\nNeedDaemonReload=no\nUnitFileState=%s\nActiveState=%s\nMainPID=1\n",
						unitName, manager.unitPath, states[enabled], activity[active]), nil
				case "daemon-reload":
					loaded = true
				case "start":
					if failStart {
						failStart = false
						return nil, errors.New("test startup failure")
					}
					active = true
				case "enable", "disable":
					enabled = action == "enable"
					owns = !loseOnLoginChange
				default:
					t.Fatalf("unexpected systemctl action %q", action)
				}
				return nil, nil
			}
			ctx := context.Background()
			profile := filepath.Join(dir, "profile")
			if err := manager.Ensure(ctx, profile, filepath.Join(dir, "registry"), daemon.ModeDownload, atLogin); err == nil {
				t.Fatal("expected start failure")
			}
			if err := manager.Ensure(ctx, profile, filepath.Join(dir, "registry"), daemon.ModeDownload, atLogin); err != nil {
				t.Fatal(err)
			}
			loginAction := "disable"
			if atLogin {
				loginAction = "enable"
			}
			if !slices.Equal(events, []string{"daemon-reload", "start", "daemon-reload", "start", loginAction}) {
				t.Fatalf("manager actions = %v", events)
			}
			if enabled != atLogin {
				t.Fatalf("enabled = %t", enabled)
			}
			if got, err := manager.State(ctx, profile, filepath.Join(dir, "registry"), daemon.ModeDownload); err != nil || got != "active" {
				t.Fatalf("state = %q, error = %v", got, err)
			}
			if err := manager.Ensure(ctx, filepath.Join(dir, "foreign"), filepath.Join(dir, "registry"), daemon.ModeDownload, atLogin); err == nil {
				t.Fatal("accepted a different profile for the existing config")
			}
			loseOnLoginChange = true
			if err := manager.Ensure(ctx, profile, filepath.Join(dir, "registry"), daemon.ModeDownload, !atLogin); err == nil {
				t.Fatal("setup succeeded after service lost profile ownership")
			}
		})
	}
}

func TestSystemdRejectsForeignUnit(t *testing.T) {
	dir := t.TempDir()
	binary := filepath.Join(dir, "groved")
	if err := os.WriteFile(binary, nil, 0700); err != nil {
		t.Fatal(err)
	}
	manager, err := NewSystemd(dir, binary)
	if err != nil {
		t.Fatal(err)
	}
	manager.unitPaths = func(context.Context) ([]string, error) { return []string{filepath.Dir(manager.unitPath)}, nil }
	manager.command = func(_ context.Context, action string, _ ...string) ([]byte, error) {
		if action != "show" {
			t.Fatalf("operated on foreign unit: %s", action)
		}
		return []byte(strings.Join([]string{"Id=" + unitName, "LoadState=loaded", "FragmentPath=/test/foreign.service", ""}, "\n")), nil
	}
	if err := manager.Ensure(context.Background(), filepath.Join(dir, "profile"), filepath.Join(dir, "registry"), daemon.ModeDownload, false); err == nil {
		t.Fatal("accepted a foreign unit")
	}
	if _, err := os.Stat(manager.configPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("configured foreign unit: %v", err)
	}
}

func TestSystemdDesktopUserManager(t *testing.T) {
	if os.Getenv("GROVE_DESKTOP_SYSTEMD_TEST") != "1" {
		t.Skip("set GROVE_DESKTOP_SYSTEMD_TEST=1 to use a disposable real user unit")
	}
	dir, err := os.MkdirTemp("", "grove-desktop-systemd-")
	if err != nil {
		t.Fatal(err)
	}
	preserve := false
	t.Cleanup(func() {
		if !preserve {
			if err := os.RemoveAll(dir); err != nil {
				t.Error(err)
			}
		}
	})
	special := filepath.Join(dir, "Grove $dev %config")
	if err := os.Mkdir(special, 0700); err != nil {
		t.Fatal(err)
	}
	config, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	binary := filepath.Join(special, "groved")
	if output, err := exec.CommandContext(ctx, "go", "build", "-o", binary, "./testdata/daemon").CombinedOutput(); err != nil {
		t.Fatalf("build fixture daemon: %v\n%s", err, output)
	}
	manager, err := NewSystemd(config, binary)
	if err != nil {
		t.Fatal(err)
	}
	instance := "groved@desktop-test-" + strconv.Itoa(os.Getpid()) + ".service"
	manager.unitPath = filepath.Join(config, "systemd", "user", instance)
	manager.configPath = filepath.Join(special, "daemon.json")
	if _, err := os.Lstat(manager.unitPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("test unit path already occupied: %v", err)
	}
	t.Cleanup(func() {
		if _, err := os.Lstat(manager.unitPath); errors.Is(err, os.ErrNotExist) {
			return
		}
		cleanup, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		if _, err := managerCommand(cleanup, "stop", instance); err != nil {
			preserve = true
			t.Errorf("fixture shutdown unconfirmed, preserving %s: %v", dir, err)
			return
		}
		properties, err := manager.properties(cleanup)
		if err != nil || properties["ActiveState"] != "inactive" || properties["MainPID"] != "0" {
			preserve = true
			t.Errorf("fixture shutdown unconfirmed, preserving %s: %v", dir, err)
			return
		}
		if _, err := managerCommand(cleanup, "disable", instance); err != nil {
			t.Error(err)
			return
		}
		if err := os.Remove(manager.unitPath); err != nil {
			t.Error(err)
			return
		}
		if _, err := managerCommand(cleanup, "daemon-reload"); err != nil {
			t.Error(err)
		}
	})
	engine := syncengine.Service{
		RegistryDir: filepath.Join(dir, "registry"),
		OpenAPI: func(context.Context, string, string) (drive.API, func() error, error) {
			return &setupDrive{}, func() error { return nil }, nil
		},
	}
	profile := filepath.Join(dir, "profile")
	if err := engine.PrepareDownload(ctx, syncengine.Options{
		ProfileDir: profile, RemoteRoot: "empty", LocalDir: filepath.Join(dir, "local"), TokenFile: filepath.Join(dir, "token.json"),
	}); err != nil {
		t.Fatal(err)
	}
	for _, atLogin := range []bool{false, true, false} {
		if err := manager.Ensure(ctx, profile, filepath.Join(dir, "registry"), daemon.ModeDownload, atLogin); err != nil {
			t.Fatal(err)
		}
		if state, err := manager.State(ctx, profile, filepath.Join(dir, "registry"), daemon.ModeDownload); err != nil || state != "active" {
			t.Fatalf("service state = %q, error = %v", state, err)
		}
	}
	first := completedAttempt(t, profile, time.Time{})
	setup := &Setup{dir: dir, engine: engine, manager: manager}
	saved := record{Version: 2, Complete: true, Prepared: true, ProfileDir: profile, RegistryDir: engine.RegistryDir, Request: Request{RootID: "empty", Destination: filepath.Join(dir, "local")}}
	if err := privatefs.WriteJSON(setup.recordPath(), saved); err != nil {
		t.Fatal(err)
	}
	for _, change := range []Change{{Action: "interval", Seconds: 60}, {Action: "login-on"}, {Action: "pause"}} {
		if err := setup.Change(ctx, change); err != nil {
			t.Fatal(err)
		}
	}
	if v := setup.Status(ctx); !v.Paused || !v.AtLogin || v.IntervalSeconds != 60 {
		t.Fatalf("unexpected settings %+v", v)
	}
	if setup.Change(ctx, Change{Action: "sync"}) == nil {
		t.Fatal("manual sync while paused")
	}
	deadline := time.Now().Add(8 * time.Second)
	for {
		r, err := daemon.LoadRecord(profile)
		if err == nil && r != nil && r.Phase == "paused" && r.Interval == time.Minute {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("daemon did not acknowledge pause")
		}
		time.Sleep(50 * time.Millisecond)
	}
	for _, action := range []string{"login-off", "resume", "sync", "sync"} {
		if err := setup.Change(ctx, Change{Action: action}); err != nil {
			t.Fatal(err)
		}
	}
	second := completedAttempt(t, profile, *first.AttemptFinishedAt)
	if first.SessionID != second.SessionID {
		t.Fatal("daemon restarted between background attempts")
	}
	testDaemonReplacement(t, setup, manager, profile, second)
}

func testDaemonReplacement(t *testing.T, setup *Setup, manager *Systemd, profile string, previous *daemon.Record) {
	t.Helper()
	staged := manager.binary + ".new"
	data, err := os.ReadFile(manager.binary)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(staged, data, 0700); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	if err := installWhenIdle(ctx, staged, manager.binary, []*Setup{setup}); err != nil {
		t.Fatal(err)
	}
	next := completedAttempt(t, profile, *previous.AttemptFinishedAt)
	if next.SessionID == previous.SessionID || next.Interval != time.Minute {
		t.Fatal("replacement daemon did not inherit the schedule")
	}
	if v := setup.Status(ctx); v.Service != "active" || v.AtLogin || v.Paused {
		t.Fatal("replacement lost service ownership or settings")
	}
}

func completedAttempt(t *testing.T, profile string, after time.Time) *daemon.Record {
	t.Helper()
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		record, err := daemon.LoadRecord(profile)
		if err != nil {
			t.Fatal(err)
		}
		if record != nil && record.Outcome == "completed" && record.AttemptFinishedAt.After(after) {
			return record
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("daemon did not complete the expected background attempt")
	return nil
}

func TestSystemdRejectsDestinationsThatOverlapServiceFiles(t *testing.T) {
	dir := t.TempDir()
	manager, err := NewSystemd(dir, filepath.Join(dir, "groved"))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{dir, filepath.Dir(manager.configPath), filepath.Join(filepath.Dir(manager.unitPath), "sync")} {
		if err := manager.ValidateDestination(path); err == nil {
			t.Fatalf("accepted overlapping destination %q", path)
		}
	}
	if err := manager.ValidateDestination(filepath.Join(dir, "separate")); err != nil {
		t.Fatal(err)
	}
}

func TestSystemdRejectsDriftedActiveUnit(t *testing.T) {
	dir := t.TempDir()
	binary := filepath.Join(dir, "groved")
	if err := os.WriteFile(binary, nil, 0700); err != nil {
		t.Fatal(err)
	}
	manager, err := NewSystemd(dir, binary)
	if err != nil {
		t.Fatal(err)
	}
	manager.unitPaths = func(context.Context) ([]string, error) { return []string{filepath.Dir(manager.unitPath)}, nil }
	manager.command = func(_ context.Context, action string, _ ...string) ([]byte, error) {
		if action != "show" {
			t.Fatalf("controlled a stale active unit: %s", action)
		}
		return fmt.Appendf(nil, "Id=%s\nLoadState=loaded\nFragmentPath=%s\nActiveState=active\nNeedDaemonReload=yes\nMainPID=1\n", unitName, manager.unitPath), nil
	}
	if err := manager.Ensure(context.Background(), filepath.Join(dir, "profile"), filepath.Join(dir, "registry"), daemon.ModeDownload, true); err == nil {
		t.Fatal("accepted stale active unit")
	}
}

func TestOwnsLeaseRequiresHoldingProcess(t *testing.T) {
	path := filepath.Join(t.TempDir(), "daemon.lock")
	lease, err := privatefs.AcquireLease(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := lease.Close(); err != nil {
			t.Error(err)
		}
	})
	if !ownsLease(os.Getpid(), path) || ownsLease(os.Getpid()+1, path) {
		t.Fatal("lease must belong to the requested PID")
	}
}

func TestSystemdRejectsUnsearchedUnitDirectory(t *testing.T) {
	dir := t.TempDir()
	binary := filepath.Join(dir, "groved")
	if err := os.WriteFile(binary, nil, 0700); err != nil {
		t.Fatal(err)
	}
	manager, err := NewSystemd(dir, binary)
	if err != nil {
		t.Fatal(err)
	}
	manager.unitPaths = func(context.Context) ([]string, error) { return []string{dir}, nil }
	manager.command = func(context.Context, string, ...string) ([]byte, error) {
		t.Fatal("called systemctl for an unsearched unit directory")
		return nil, nil
	}
	err = manager.Ensure(context.Background(), filepath.Join(dir, "profile"), filepath.Join(dir, "registry"), daemon.ModeDownload, false)
	if err == nil || !strings.Contains(err.Error(), "XDG_CONFIG_HOME") {
		t.Fatalf("mismatched unit directory error = %v", err)
	}
	for _, path := range []string{manager.configPath, manager.unitPath} {
		if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("wrote %s in an unsearched unit directory: %v", path, err)
		}
	}
}

func desktopFixture(t *testing.T) (*Setup, *Systemd, string, Request) {
	t.Helper()
	dir := t.TempDir()
	manager, err := NewSystemd(dir, filepath.Join(dir, "groved"))
	if err != nil {
		t.Fatal(err)
	}
	manager.verify = func(int, string, string, string) bool { return true }
	manager.command = func(_ context.Context, _ string, _ ...string) ([]byte, error) {
		return fmt.Appendf(nil, "Id=%s\nLoadState=loaded\nFragmentPath=%s\nNeedDaemonReload=no\nUnitFileState=enabled\nActiveState=active\nMainPID=1\n", unitName, manager.unitPath), nil
	}
	if err := installFile(manager.unitPath, manager.unitContent()); err != nil {
		t.Fatal(err)
	}
	profile := filepath.Join(dir, "profile")
	registry := filepath.Join(dir, "registry")
	if err := manager.ensureConfig(profile, registry, daemon.ModeDownload); err != nil {
		t.Fatal(err)
	}
	s := &Setup{dir: dir, manager: manager, engine: syncengine.Service{RegistryDir: registry, OpenAPI: func(context.Context, string, string) (drive.API, func() error, error) {
		return &setupDrive{}, func() error { return nil }, nil
	}}}
	req := Request{RootID: "my-drive", Destination: filepath.Join(dir, "local")}
	if err := privatefs.WriteJSON(s.recordPath(), record{Version: 2, Complete: true, Prepared: true, ProfileDir: profile, RegistryDir: registry, Request: req}); err != nil {
		t.Fatal(err)
	}
	return s, manager, profile, req
}

func TestDesktopChanges(t *testing.T) {
	s, manager, profile, req := desktopFixture(t)
	dir := s.dir
	state := syncengine.State{Version: 2, Binding: syncengine.Binding{RemoteRoot: req.RootID, LocalDir: req.Destination, TokenFile: s.token(record{})}}
	save := func() {
		if err := privatefs.WriteJSON(filepath.Join(profile, "state.json"), state); err != nil {
			t.Fatal(err)
		}
	}
	save()
	change := func(c Change, success bool) {
		t.Helper()
		if err := s.Change(t.Context(), c); (err == nil) != success {
			t.Fatalf("%v unexpected result %v", c, err)
		}
	}
	upload := Change{Action: "two-way"}
	change(upload, false)
	state.PopulationComplete = true
	save()
	change(upload, false)
	change(Change{Action: "interval", Seconds: -1}, false)
	change(Change{Action: "folders", FolderIDs: []string{"A"}}, true)
	view, err := s.Folders(t.Context())
	if err != nil || view.All || !slices.Equal(view.Selected, []string{"A"}) {
		t.Fatalf("folder selection %+v %v", view, err)
	}
	change(upload, false)
	change(Change{Action: "folders"}, true)
	change(upload, false)
	save()
	scope, _ := auth.Scope("read-write")
	token := auth.Record{Version: 1, ClientID: "test", ClientSecretPath: filepath.Join(dir, "client"), Scopes: []string{scope}, Token: &oauth2.Token{AccessToken: "test", RefreshToken: "test"}}
	if err := privatefs.WriteJSON(s.token(record{}), token); err != nil {
		t.Fatal(err)
	}
	change(Change{Action: "watch-on"}, false)
	state.SkippedFiles = []syncengine.SkippedFile{{Path: "Link", Reason: "shortcut"}}
	save()
	change(upload, false)
	state.SkippedFiles = nil
	save()
	change(upload, true)
	change(Change{Action: "watch-on"}, true)
	if !s.Status(t.Context()).WatchLocal {
		t.Fatal("watch setting lost")
	}
	change(Change{Action: "watch-off"}, true)
	if s.Status(t.Context()).WatchLocal {
		t.Fatal("watch still enabled")
	}
	change(Change{Action: "watch-on"}, true)
	if !s.Status(t.Context()).TwoWay {
		t.Fatal("saved direction missing")
	}
	change(Change{Action: "folders", FolderIDs: []string{"A"}}, true)
	change(Change{Action: "download"}, true)
	if s.Status(t.Context()).WatchLocal {
		t.Fatal("watch survived download-only switch")
	}
	stamp := time.Now().UTC()
	next := stamp.Add(time.Minute)
	r := daemon.Record{Version: 1, SessionID: "test", Interval: time.Minute, Mode: daemon.ModeDownload, Phase: "waiting", UpdatedAt: stamp, AttemptStartedAt: &stamp, AttemptFinishedAt: &stamp, NextAttemptAt: &next, Outcome: "completed"}
	if err := daemon.SaveRecord(profile, r); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		change(Change{Action: "sync"}, true)
	}
	cfg, err := daemon.LoadConfig(manager.configPath)
	if err != nil || cfg.RequestID != 1 || cfg.Mode != daemon.ModeDownload || cfg.Interval != 5*time.Minute {
		t.Fatalf("settings %+v %v", cfg, err)
	}
}

func TestDesktopIgnore(t *testing.T) {
	s, _, profile, req := desktopFixture(t)
	ctx := t.Context()
	state := syncengine.State{Version: 2, PopulationComplete: true, Binding: syncengine.Binding{RemoteRoot: req.RootID, LocalDir: req.Destination, TokenFile: s.token(record{})}}
	if err := privatefs.WriteJSON(filepath.Join(profile, "state.json"), state); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(req.Destination, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(req.Destination, "a.tmp"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	rules := "*.tmp"
	view, err := s.Ignore(ctx, &rules)
	if err != nil || !slices.Equal(view.Paths, []string{"a.tmp"}) {
		t.Fatalf("%v %v", view, err)
	}
	if err = s.Change(ctx, Change{Action: "ignore", Ignore: &view}); err != nil {
		t.Fatal(err)
	}
	saved, err := s.Ignore(ctx, nil)
	if err != nil || saved.Rules != rules || saved.Revision != 1 {
		t.Fatalf("%v %v", saved, err)
	}
	rules = ""
	view, err = s.Ignore(ctx, &rules)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Change(ctx, Change{Action: "ignore", Ignore: &view}); err != nil {
		t.Fatal(err)
	}
	if !s.Status(ctx).NeedsDownload {
		t.Fatal("missing pending download after removing exclusion")
	}
}

func TestDesktopBandwidth(t *testing.T) {
	s, m, profile, _ := desktopFixture(t)
	if err := os.MkdirAll(profile, 0700); err != nil {
		t.Fatal(err)
	}
	cfg, err := daemon.LoadConfig(m.configPath)
	if err != nil || cfg.Limits != (drive.Limits{}) {
		t.Fatal("expected unlimited defaults")
	}
	lease, err := cfg.LockSettings()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = lease.Close() }()
	limits := drive.Limits{UploadKiB: 512, DownloadKiB: 2048}
	if err = s.Change(t.Context(), Change{Action: "bandwidth", Limits: &limits}); err != nil {
		t.Fatal(err)
	}
	if err = s.Change(t.Context(), Change{Action: "pause"}); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []*drive.Limits{nil, {UploadKiB: -1}, {DownloadKiB: 1048577}} {
		if s.Change(t.Context(), Change{Action: "bandwidth", Limits: bad}) == nil {
			t.Fatal("accepted invalid limits")
		}
	}
	cfg, err = daemon.LoadConfig(m.configPath)
	if err != nil || cfg.Limits != limits || !cfg.Paused || s.Status(t.Context()).Limits != limits {
		t.Fatalf("saved limits %+v %v", cfg.Limits, err)
	}
	if err = s.Change(t.Context(), Change{Action: "bandwidth", Limits: &drive.Limits{}}); err != nil {
		t.Fatal(err)
	}
	if s.Status(t.Context()).Limits != (drive.Limits{}) {
		t.Fatal("unlimited not restored")
	}
}

func TestDesktopRetryAfterServiceCrash(t *testing.T) {
	s, manager, profile, req := desktopFixture(t)
	state := syncengine.State{Version: 2, PopulationComplete: true, Binding: syncengine.Binding{
		RemoteRoot: req.RootID, LocalDir: req.Destination, TokenFile: s.token(record{}),
	}}
	if err := privatefs.WriteJSON(filepath.Join(profile, "state.json"), state); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manager.binary, []byte("#!/bin/sh\nexit 1\n"), 0700); err != nil {
		t.Fatal(err)
	}
	manager.unitPaths = func(context.Context) ([]string, error) {
		return []string{filepath.Dir(manager.unitPath)}, nil
	}
	if err := s.Change(t.Context(), Change{Action: "pause"}); err != nil {
		t.Fatal(err)
	}
	original, err := os.ReadFile(manager.configPath)
	if err != nil {
		t.Fatal(err)
	}
	active := false
	starts := 0
	manager.command = func(_ context.Context, action string, _ ...string) ([]byte, error) {
		switch action {
		case "show":
			status := "ActiveState=failed\nMainPID=0"
			if active {
				status = "ActiveState=active\nMainPID=1"
			}
			return fmt.Appendf(nil, "Id=%s\nLoadState=loaded\nFragmentPath=%s\nNeedDaemonReload=no\nUnitFileState=enabled\n%s\n", unitName, manager.unitPath, status), nil
		case "daemon-reload":
		case "start":
			starts++
			active = starts == 2
		default:
			t.Fatalf("unexpected systemctl action %q", action)
		}
		return nil, nil
	}
	if err := s.Retry(t.Context()); err == nil || starts != 1 {
		t.Fatalf("start followed by immediate exit: starts=%d err=%v", starts, err)
	}
	if view := s.Status(t.Context()); view.Stage != "ready" || view.Service != "failed" || !view.Paused || !view.AtLogin {
		t.Fatalf("lost service failure or preferences: %+v", view)
	}
	if err := s.Change(t.Context(), Change{Action: "resume"}); err == nil {
		t.Fatal("accepted controls while service was down")
	}
	if err := s.Retry(t.Context()); err != nil {
		t.Fatal(err)
	}
	if view := s.Status(t.Context()); view.Service != "active" || !view.Paused || !view.AtLogin {
		t.Fatalf("retry lost service preferences: %+v", view)
	}
	if data, err := os.ReadFile(manager.configPath); err != nil || string(data) != string(original) {
		t.Fatalf("service retry changed the configuration: %v", err)
	}
	verify := manager.verify
	manager.verify = func(int, string, string, string) bool { return false }
	if err := s.Retry(t.Context()); err == nil || starts != 2 {
		t.Fatalf("retry must reject an unverified running service: starts=%d err=%v", starts, err)
	}
	manager.verify = verify
	if err := s.Change(t.Context(), Change{Action: "resume"}); err != nil {
		t.Fatal(err)
	}
}

func TestDisableWatchAfterServiceFailure(t *testing.T) {
	s, m, _, _ := desktopFixture(t)
	cfg, err := daemon.LoadConfig(m.configPath)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Mode, cfg.WatchLocal = daemon.ModeTwoWay, true
	if err := cfg.SaveDesktop(); err != nil {
		t.Fatal(err)
	}
	m.command = func(context.Context, string, ...string) ([]byte, error) {
		return fmt.Appendf(nil, "Id=%s\nLoadState=loaded\nFragmentPath=%s\nNeedDaemonReload=no\nUnitFileState=enabled\nActiveState=failed\nMainPID=0\n", unitName, m.unitPath), nil
	}
	if err := s.Change(t.Context(), Change{Action: "watch-off"}); err != nil {
		t.Fatal(err)
	}
	if view := s.Status(t.Context()); view.WatchLocal || !view.TwoWay || view.Service != "failed" {
		t.Fatalf("unexpected recovery settings %+v", view)
	}
	if s.Change(t.Context(), Change{Action: "watch-on"}) == nil {
		t.Fatal("enabled while failed")
	}
}

func TestActivityPreference(t *testing.T) {
	s, m, _, _ := desktopFixture(t)
	before, err := os.ReadFile(m.configPath)
	if err != nil {
		t.Fatal(err)
	}
	if s.Status(t.Context()).ShowUnchanged {
		t.Fatal("unchanged checks visible by default")
	}
	for _, action := range []string{"show-unchanged", "hide-unchanged"} {
		if err := s.Change(t.Context(), Change{Action: action}); err != nil {
			t.Fatal(err)
		}
		saved, err := s.readRecord()
		if err != nil || saved.ShowUnchanged != (action == "show-unchanged") || s.Status(t.Context()).ShowUnchanged != saved.ShowUnchanged {
			t.Fatalf("preference not persisted for %s: %v", action, err)
		}
	}
	after, err := os.ReadFile(m.configPath)
	if err != nil || string(before) != string(after) {
		t.Fatal("activity preference changed daemon configuration")
	}
}
