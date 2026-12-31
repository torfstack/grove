//go:build linux && grove_desktop

package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestOpenFolderLauncher(t *testing.T) {
	dir := t.TempDir()
	result := filepath.Join(dir, "args")
	destination := filepath.Join(dir, "My Drive")
	t.Setenv("PATH", dir)
	t.Setenv("GROVE_FOLDER_TEST_ARGS", result)
	stub := filepath.Join(dir, "xdg-open")
	if err := os.WriteFile(stub, []byte("#!/bin/sh\nprintf '%s\\n' \"$#\" \"$1\" > \"$GROVE_FOLDER_TEST_ARGS\"\n"), 0700); err != nil {
		t.Fatal(err)
	}
	cmd, err := launchFolder(t.Context(), destination)
	if err != nil {
		t.Fatal(err)
	}
	if err := awaitFolderLaunch(cmd); err != nil {
		t.Fatal(err)
	}
	args, err := os.ReadFile(result)
	if err != nil || string(args) != "1\n"+destination+"\n" {
		t.Fatal("launcher did not pass exactly one path argument", err)
	}
	if err := os.WriteFile(stub, []byte("#!/bin/sh\nprintf '%s\\n' \"$1\" >&2\nexit 1\n"), 0700); err != nil {
		t.Fatal(err)
	}
	cmd, err = launchFolder(t.Context(), destination)
	if err != nil {
		t.Fatal(err)
	}
	if err := awaitFolderLaunch(cmd); err == nil || strings.Contains(err.Error(), destination) {
		t.Fatal("launch failure was missing or exposed the destination")
	}
	if err := os.Remove(stub); err != nil {
		t.Fatal(err)
	}
	if _, err := launchFolder(t.Context(), destination); err == nil || strings.Contains(err.Error(), destination) {
		t.Fatal("start failure was missing or exposed the destination")
	}
}

func TestOpenFolderForegroundLauncher(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	stub := filepath.Join(dir, "xdg-open")
	if err := os.WriteFile(stub, []byte("#!/bin/sh\nexec /bin/sleep 5\n"), 0700); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	started := time.Now()
	cmd, err := launchFolder(ctx, filepath.Join(dir, "My Drive"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill() }()
	cancel()
	if err := awaitFolderLaunch(cmd); err != nil {
		t.Fatalf("foreground opener did not survive request cancellation: %v", err)
	}
	if time.Since(started) >= 3*time.Second {
		t.Fatal("folder launch waited for the foreground opener")
	}
}
