package main

import (
	"net"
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

// The guest starts this loopback fixture before LightDM on each boot.
func TestBootDrive(t *testing.T) {
	if os.Getenv("GROVE_GUEST_TEST") != "1" {
		t.Skip("requires disposable guest")
	}
	if os.Getenv("HOME") != "/home/grovefixture" {
		t.Fatal("wrong guest")
	}
	const dir = "/home/grovefixture/run"
	phase := "2"
	if _, err := os.Stat("/var/lib/grove-boot-id"); os.IsNotExist(err) {
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		processFixtureAt(t, dir, dir, dir+"/registry")
	} else {
		phase = "3"
		data, err := os.ReadFile(dir + "/local/a")
		if err != nil || string(data) != "revision 2" {
			t.Fatal("missing previous download")
		}
	}
	remote := &processDrive{data: "revision " + phase, version: phase}
	ln, err := net.Listen("tcp", "127.0.0.1:8899")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("/run/grove-fixture/ready", []byte(phase), 0600); err != nil {
		t.Fatal(err)
	}
	t.Fatal(http.Serve(ln, http.HandlerFunc(remote.serve)))
}
