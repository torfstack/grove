//go:build linux && grove_desktop

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOtherAccountUsesSeparateService(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("ARGS", filepath.Join(dir, "args"))
	if err := os.WriteFile(filepath.Join(dir, "systemd-run"), []byte("#!/bin/sh\necho \"$@\" > \"$ARGS\"\n"), 0700); err != nil {
		t.Fatal(err)
	}
	d := Desktop{number: 1}
	if err := d.OpenOtherAccount(t.Context()); err != nil {
		t.Fatal(err)
	}
	args, err := os.ReadFile(os.Getenv("ARGS"))
	if err != nil || !strings.HasPrefix(string(args), "--user --quiet --collect ") || !strings.Contains(string(args), "--setenv=XDG_CONFIG_HOME") || !strings.HasSuffix(string(args), "--account 2\n") {
		t.Fatal("expected independent account 2 service with the same configuration home")
	}
}
