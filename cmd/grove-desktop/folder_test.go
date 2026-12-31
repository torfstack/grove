//go:build linux && grove_desktop

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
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
	if err := launchFolder(t.Context(), destination); err != nil {
		t.Fatal(err)
	}
	args, err := os.ReadFile(result)
	if err != nil || string(args) != "1\n"+destination+"\n" {
		t.Fatal("launcher did not pass exactly one path argument", err)
	}
	if err := os.WriteFile(stub, []byte("#!/bin/sh\nprintf '%s\\n' \"$1\" >&2\nexit 1\n"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := launchFolder(t.Context(), destination); err == nil || strings.Contains(err.Error(), destination) {
		t.Fatal("launch failure was missing or exposed the destination")
	}
}
