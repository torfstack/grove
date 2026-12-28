package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// The disposable login harness preserves only the fixture home between sessions.
func TestDaemonLoginCycle(t *testing.T) {
	phase := os.Getenv("GROVE_LOGIN_PHASE")
	if phase == "" {
		t.Skip("requires the disposable Linux login harness")
	}
	if _, err := os.Stat("/.dockerenv"); err != nil || os.Getenv("HOME") != "/home/grovefixture" {
		t.Fatal("requires isolated fixture account")
	}
	base := "/home/grovefixture/run"
	registry := filepath.Join(base, "registry")
	var f *processFixture
	switch phase {
	case "first":
		if err := os.Mkdir(base, 0700); err != nil {
			t.Fatal(err)
		}
		f = processFixtureAt(t, base, base, registry)
	case "second":
		remote := &processDrive{data: "after login", version: "2"}
		server := httptest.NewServer(http.HandlerFunc(remote.serve))
		t.Cleanup(server.Close)
		f = &processFixture{url: server.URL, service: processService(server.URL, registry), remote: remote, config: processConfig(t, filepath.Join(base, "profile"))}
	default:
		t.Fatal("unknown phase")
	}
	child := startDaemonChild(t, f, f.config)
	waitReady(t, child, func() bool {
		data, err := os.ReadFile(filepath.Join(base, "local", "a"))
		return err == nil && string(data) == f.remote.data && waiting(filepath.Join(base, "profile"))
	})
	if err := child.cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	if err := waitProcess(t, child); err != nil {
		t.Fatal(err)
	}
}
