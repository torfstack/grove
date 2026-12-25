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

	"github.com/torfstack/grove/internal/daemon"
	"github.com/torfstack/grove/internal/drive"
	"github.com/torfstack/grove/internal/privatefs"
	"github.com/torfstack/grove/internal/syncengine"
)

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
	second := completedAttempt(t, profile, *first.AttemptFinishedAt)
	if first.SessionID != second.SessionID {
		t.Fatal("daemon restarted between background attempts")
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
