package desktop

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/torfstack/grove/internal/auth"
	"github.com/torfstack/grove/internal/daemon"
	"github.com/torfstack/grove/internal/drive"
	"github.com/torfstack/grove/internal/privatefs"
	"github.com/torfstack/grove/internal/syncengine"
)

func macFixture(t *testing.T) (*Setup, *launchManager, Request) {
	t.Helper()
	root, err := privatefs.Canonical(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	home := filepath.Join(root, "Alex & Sam")
	binary := filepath.Join(root, "Grove Test.app", "Contents", "Helpers", "groved")
	if err := os.MkdirAll(filepath.Dir(binary), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(binary, []byte("#!/bin/sh\nexit 1\n"), 0700); err != nil {
		t.Fatal(err)
	}
	engine := syncengine.Service{OpenAPI: func(context.Context, string, string) (drive.API, func() error, error) {
		return &setupDrive{}, func() error { return nil }, nil
	}}
	setup, err := newMacAccount(home, binary, fmt.Sprintf("fixture-%d", os.Getpid()), auth.Service{}, engine)
	if err != nil {
		t.Fatal(err)
	}
	return setup, setup.manager.(*launchManager), Request{RootID: "my-drive", Destination: filepath.Join(home, "Drive"), FolderIDs: []string{"A"}}
}

func TestMacSetupRecovery(t *testing.T) {
	s, m, req := macFixture(t)
	if got := s.MenuStatus(t.Context()); got.Stage != "setup" || got.ConnectionKey != "" {
		t.Fatal("unexpected menu before setup")
	}
	ctx := t.Context()
	if err := s.Start(ctx, req); !errors.Is(err, ErrManualLoad) {
		t.Fatalf("setup: %v", err)
	}
	if got := s.Status(ctx); got.Stage != "service" || got.Service != "inactive" || !s.NeedsManualLoad(ctx, got) {
		t.Fatalf("unexpected stage %q service %q", got.Stage, got.Service)
	}
	if _, err := os.Lstat(m.login); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("login item created without consent")
	}
	if err := os.Remove(m.plist); err != nil {
		t.Fatal(err)
	}
	if err := s.Retry(ctx); !errors.Is(err, ErrManualLoad) {
		t.Fatalf("resume: %v", err)
	}
	if err := os.WriteFile(m.plist, []byte("foreign"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := s.Retry(ctx); err == nil || errors.Is(err, ErrManualLoad) {
		t.Fatal("accepted changed agent")
	}
	if s.NeedsManualLoad(ctx, s.Status(ctx)) {
		t.Fatal("recommended a foreign agent")
	}
	if data, err := os.ReadFile(m.plist); err != nil || string(data) != "foreign" {
		t.Fatal("overwrote changed agent")
	}
}

func TestMacLoginAndOwnership(t *testing.T) {
	s, m, req := macFixture(t)
	req.AtLogin = true
	ctx := t.Context()
	if err := s.Start(ctx, req); !errors.Is(err, ErrManualLoad) {
		t.Fatal(err)
	}
	for _, path := range []string{m.plist, m.login, m.config} {
		info, err := os.Stat(path)
		if err != nil || info.Mode().Perm() != 0600 {
			t.Fatalf("not private: %v", err)
		}
		if m.ValidateDestination(filepath.Dir(path)) == nil {
			t.Fatal("allowed service overlap")
		}
	}
	cfg, err := daemon.LoadConfig(m.config)
	if err != nil {
		t.Fatal(err)
	}
	lease, err := privatefs.AcquireLease(filepath.Join(cfg.ProfileDir, "daemon.lock"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := lease.Close(); err != nil {
			t.Error(err)
		}
	}()
	if err := s.Retry(ctx); err == nil || errors.Is(err, ErrManualLoad) {
		t.Fatal("accepted foreign owner")
	}
}

func TestMacBundleAndAccountPaths(t *testing.T) {
	_, m, _ := macFixture(t)
	home := filepath.Dir(filepath.Dir(filepath.Dir(m.root)))
	t.Setenv("HOME", home)
	exe := filepath.Join(filepath.Dir(filepath.Dir(m.binary)), "MacOS", "grove-desktop")
	setup, err := NewMacAccount(exe, 2, auth.Service{}, syncengine.Service{})
	if err != nil {
		t.Fatal(err)
	}
	if setup.dir != filepath.Join(m.root, "desktop2") || setup.manager.(*launchManager).binary != m.binary {
		t.Fatal("wrong account or helper")
	}
	if err := os.MkdirAll(m.root, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(home, filepath.Dir(m.config)); err != nil {
		t.Fatal(err)
	}
	if _, err := NewMacAccount(exe, 1, auth.Service{}, syncengine.Service{}); err == nil {
		t.Fatal("accepted redirected daemon directory")
	}
}

func TestMacRejectsChangedBinding(t *testing.T) {
	s, m, req := macFixture(t)
	if err := s.Start(t.Context(), req); !errors.Is(err, ErrManualLoad) {
		t.Fatal(err)
	}
	cfg, err := daemon.LoadConfig(m.config)
	if err != nil {
		t.Fatal(err)
	}
	cfg.RegistryDir = filepath.Join(m.root, "other")
	if err := cfg.SaveDesktop(); err != nil {
		t.Fatal(err)
	}
	if err := s.Retry(t.Context()); err == nil || errors.Is(err, ErrManualLoad) {
		t.Fatal("reused changed registry")
	}
	if got, err := daemon.LoadConfig(m.config); err != nil || got.RegistryDir != cfg.RegistryDir {
		t.Fatal("overwrote changed configuration")
	}
}

func TestMacDisableLoginAfterStop(t *testing.T) {
	s, m, req := macFixture(t)
	ctx := t.Context()
	req.AtLogin = true
	if err := s.Start(ctx, req); !errors.Is(err, ErrManualLoad) {
		t.Fatal(err)
	}
	s.manager = loadedFixture{m}
	if err := s.Retry(ctx); err != nil {
		t.Fatal(err)
	}
	s.manager = m
	view := s.Status(ctx)
	if !view.AtLogin || view.Service != "inactive" {
		t.Fatal("missing inactive job")
	}
	if err := s.ChangeForConnection(ctx, view.ConnectionKey, Change{Action: "login-off"}); err != nil {
		t.Fatal(err)
	}
	if got := s.Status(ctx); got.AtLogin || !s.NeedsManualLoad(ctx, got) {
		t.Fatal("disable changed runtime job")
	}
	if err := s.ChangeForConnection(ctx, view.ConnectionKey, Change{Action: "login-on"}); err == nil {
		t.Fatal("enabled login while inactive")
	}
}

func TestMacLoginChangeRejectsForeignFile(t *testing.T) {
	s, m, req := macFixture(t)
	ctx := t.Context()
	if err := s.Start(ctx, req); !errors.Is(err, ErrManualLoad) {
		t.Fatal(err)
	}
	if err := m.setLogin(ctx, false, true); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(m.login, []byte("foreign"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, next := range []bool{false, true} {
		if err := m.setLogin(ctx, true, next); err == nil {
			t.Fatal("accepted changed login item")
		}
	}
	if data, err := os.ReadFile(m.login); err != nil || string(data) != "foreign" {
		t.Fatal("changed another login item")
	}
}
