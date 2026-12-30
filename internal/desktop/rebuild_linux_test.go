package desktop

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/torfstack/grove/internal/daemon"
	"github.com/torfstack/grove/internal/privatefs"
)

func TestDevelopmentRestart(t *testing.T) {
	s, m, profile, _ := desktopFixture(t)
	if err := os.MkdirAll(profile, 0700); err != nil {
		t.Fatal(err)
	}
	cfg, err := daemon.LoadConfig(m.configPath)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Paused = true
	if err := cfg.SaveDesktop(); err != nil {
		t.Fatal(err)
	}
	restarted := false
	original := m.command
	m.command = func(ctx context.Context, action string, args ...string) ([]byte, error) {
		if action == "show" {
			return original(ctx, action, args...)
		}
		if action != "try-restart" || len(args) != 1 || args[0] != unitName || restarted {
			t.Fatalf("unexpected command %s %v", action, args)
		}
		if lock, err := cfg.LockSettings(); !errors.Is(err, privatefs.ErrLocked) {
			t.Fatalf("attempt allowed during restart: %v %v", lock, err)
		}
		restarted = true
		return nil, nil
	}
	staged := filepath.Join(t.TempDir(), "groved")
	if err := os.WriteFile(staged, []byte("new"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(m.binary, []byte("old"), 0700); err != nil {
		t.Fatal(err)
	}
	m.verify = func(_ int, binary, _, dir string) bool {
		data, err := os.ReadFile(binary)
		return err == nil && dir == profile && string(data) == map[bool]string{true: "new", false: "old"}[restarted]
	}
	guard, err := cfg.LockSettings()
	if err != nil {
		t.Fatal(err)
	}
	err = installBuild(t.Context(), staged, m.binary, []*Setup{s})
	if !errors.Is(err, privatefs.ErrLocked) || restarted {
		t.Fatalf("interrupted sync: %v", err)
	}
	if err := guard.Close(); err != nil {
		t.Fatal(err)
	}
	if err := installBuild(t.Context(), staged, m.binary, []*Setup{s}); err != nil || !restarted {
		t.Fatalf("restart=%v err=%v", restarted, err)
	}
	saved, err := daemon.LoadConfig(m.configPath)
	if err != nil || saved != cfg {
		t.Fatal("settings changed")
	}
	guard, err = cfg.LockSettings()
	if err != nil {
		t.Fatal(err)
	}
	if err := guard.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestDevelopmentBuildBoundaries(t *testing.T) {
	for _, state := range []string{"inactive", "failed", "foreign", "unverified", "drifted"} {
		t.Run(state, func(t *testing.T) {
			s, m, profile, _ := desktopFixture(t)
			if err := os.MkdirAll(profile, 0700); err != nil {
				t.Fatal(err)
			}
			if state == "foreign" {
				m.binary = filepath.Join(t.TempDir(), "groved")
			}
			m.verify = func(int, string, string, string) bool { return false }
			m.command = func(_ context.Context, action string, _ ...string) ([]byte, error) {
				if action != "show" || state == "foreign" {
					t.Fatalf("unexpected systemctl %s", action)
				}
				active := state
				if state == "unverified" || state == "drifted" {
					active = "active"
				}
				return fmt.Appendf(nil, "Id=%s\nLoadState=loaded\nFragmentPath=%s\nNeedDaemonReload=%s\nActiveState=%s\nMainPID=1\n", unitName, m.unitPath, map[bool]string{true: "yes", false: "no"}[state == "drifted"], active), nil
			}
			staged := filepath.Join(t.TempDir(), "groved")
			if err := os.WriteFile(staged, []byte("new"), 0700); err != nil {
				t.Fatal(err)
			}
			err := installBuild(t.Context(), staged, m.binary, []*Setup{s})
			blocked := state == "unverified" || state == "drifted"
			if (err != nil) != blocked {
				t.Fatalf("install: %v", err)
			}
			if _, err := os.Stat(staged); (err == nil) != blocked {
				t.Fatal("unexpected binary replacement")
			}
		})
	}
}

func TestDevelopmentBuildWaitsForBothAccounts(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "groved")
	staged := binary + ".new"
	if err := os.WriteFile(staged, []byte("new"), 0700); err != nil {
		t.Fatal(err)
	}
	var accounts []*Setup
	var configs []daemon.Config
	var restarts []string
	for _, instance := range []string{"desktop", "desktop2"} {
		s, m, profile, _ := desktopFixture(t)
		if err := os.MkdirAll(profile, 0700); err != nil {
			t.Fatal(err)
		}
		m.binary = binary
		unit := "groved@" + instance + ".service"
		m.unitPath = filepath.Join(t.TempDir(), unit)
		if err := installFile(m.unitPath, m.unitContent()); err != nil {
			t.Fatal(err)
		}
		cfg, err := daemon.LoadConfig(m.configPath)
		if err != nil {
			t.Fatal(err)
		}
		configs = append(configs, cfg)
		accounts = append(accounts, s)
		m.command = func(_ context.Context, action string, args ...string) ([]byte, error) {
			switch action {
			case "show":
				return fmt.Appendf(nil, "Id=%s\nLoadState=loaded\nFragmentPath=%s\nNeedDaemonReload=no\nActiveState=active\nMainPID=1\n", unit, m.unitPath), nil
			case "try-restart":
				restarts = append(restarts, args...)
				if instance == "desktop" {
					return nil, errors.New("first service failed")
				}
				return nil, nil
			default:
				t.Fatalf("unexpected action %s", action)
			}
			return nil, nil
		}
	}
	busy, err := configs[1].LockSettings()
	if err != nil {
		t.Fatal(err)
	}
	if err := installBuild(t.Context(), staged, binary, accounts); !errors.Is(err, privatefs.ErrLocked) || len(restarts) != 0 {
		t.Fatalf("restart during sync: %v %v", restarts, err)
	}
	if _, err := os.Stat(staged); err != nil {
		t.Fatal("replaced busy daemon")
	}
	idle, err := configs[0].LockSettings()
	if err != nil {
		t.Fatal("first account stayed locked")
	}
	if err := errors.Join(idle.Close(), busy.Close()); err != nil {
		t.Fatal(err)
	}
	err = installWhenIdle(t.Context(), staged, binary, accounts)
	if err == nil || !slices.Equal(restarts, []string{"groved@desktop.service", "groved@desktop2.service"}) {
		t.Fatalf("restart failure handling: %v %v", restarts, err)
	}
}

func TestDevelopmentBuildCancellation(t *testing.T) {
	s, m, profile, _ := desktopFixture(t)
	if err := os.MkdirAll(profile, 0700); err != nil {
		t.Fatal(err)
	}
	staged := filepath.Join(t.TempDir(), "groved")
	if err := os.WriteFile(staged, []byte("new"), 0700); err != nil {
		t.Fatal(err)
	}
	guard, err := privatefs.Acquire(filepath.Join(s.dir, "setup.lock"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	err = installWhenIdle(ctx, staged, m.binary, []*Setup{s})
	if closeErr := guard.Close(); closeErr != nil {
		t.Fatal(closeErr)
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation lost: %v", err)
	}
	if _, err := os.Stat(staged); err != nil {
		t.Fatal("cancelled build replaced groved")
	}
}
