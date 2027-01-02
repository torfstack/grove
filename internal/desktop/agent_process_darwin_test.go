package desktop

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/torfstack/grove/internal/daemon"
	"github.com/torfstack/grove/internal/privatefs"
)

func TestMacDesktopProcess(t *testing.T) {
	if os.Getenv("GROVE_TEST_MAC_AGENT") != "1" {
		t.Skip("requires a graphical launchd session")
	}
	s, m, req := macFixture(t)
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	if err := os.Remove(m.binary); err != nil {
		t.Fatal(err)
	}
	build := exec.CommandContext(ctx, "go", "build", "-o", m.binary, "../../cmd/groved")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v %s", err, output)
	}
	if err := s.Start(ctx, req); !errors.Is(err, ErrManualLoad) {
		t.Fatal(err)
	}
	cfg, err := daemon.LoadConfig(m.config)
	if err != nil {
		t.Fatal(err)
	}
	summary, err := s.engine.InspectProfile(ctx, cfg.ProfileDir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.engine.RunExisting(ctx, cfg.ProfileDir, summary.Binding, false); err != nil {
		t.Fatal(err)
	}
	cfg.Paused = true
	if err := cfg.SaveDesktop(); err != nil {
		t.Fatal(err)
	}
	for i := range 2 {
		testAgentSession(t, ctx, s, m, cfg, i == 0)
		if err := s.Retry(ctx); !errors.Is(err, ErrManualLoad) {
			t.Fatalf("stop did not require manual load: %v", err)
		}
	}
}

func testAgentSession(t *testing.T, ctx context.Context, s *Setup, m *launchManager, cfg daemon.Config, restart bool) {
	t.Helper()
	domain := fmt.Sprintf("gui/%d", os.Geteuid())
	source := m.plist
	if !restart {
		source = m.login
	}
	if err := exec.CommandContext(ctx, "/bin/launchctl", "bootstrap", domain, source).Run(); err != nil {
		t.Fatal(err)
	}
	stopped := false
	defer func() {
		if !stopped {
			if err := exec.Command("/bin/launchctl", "bootout", domain+"/com.torfstack.groved."+m.instance).Run(); err != nil {
				t.Errorf("fixture cleanup: %v", err)
			}
		}
	}()
	agent, err := m.agent(cfg.ProfileDir, cfg.RegistryDir, cfg.Mode)
	if err != nil {
		t.Fatal(err)
	}
	wait, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := waitForAgent(wait, agent, true); err != nil {
		state, observeErr := agent.Observe(ctx)
		t.Fatalf("startup: %v, %v, %v", err, state, observeErr)
	}
	if err := s.Retry(ctx); err != nil {
		t.Fatal(err)
	}
	if view := s.Status(ctx); view.Stage != "ready" || view.Service != "active" || !view.Paused {
		t.Fatalf("unexpected stage %q service %q", view.Stage, view.Service)
	}
	if lease, err := privatefs.AcquireLease(filepath.Join(cfg.ProfileDir, "daemon.lock")); !errors.Is(err, privatefs.ErrLocked) {
		if lease != nil {
			_ = lease.Close()
		}
		t.Fatalf("missing daemon exclusion: %v", err)
	}
	before, err := daemon.LoadRecord(cfg.ProfileDir)
	if err != nil || before == nil {
		t.Fatal("missing running job", err)
	}
	home := filepath.Dir(filepath.Dir(filepath.Dir(m.root)))
	reopened, err := newMacAccount(home, m.binary, m.instance, s.auth, s.engine)
	if err != nil {
		t.Fatal(err)
	}
	view := reopened.Status(ctx)
	if view.Stage != "ready" || !view.Paused || view.Service != "active" || reopened.NeedsManualLoad(ctx, view) {
		t.Fatal("failed to reconnect")
	}
	if _, err := reopened.ActivityForConnection(view.ConnectionKey); err != nil {
		t.Fatal(err)
	}
	if _, err := reopened.ExportDiagnostics(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := reopened.Conflicts(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := reopened.BrowseShared(ctx, view.ConnectionKey, nil); err != nil {
		t.Fatal(err)
	}
	action := "login-off"
	if restart {
		action = "login-on"
	}
	if err := reopened.ChangeForConnection(ctx, view.ConnectionKey, Change{Action: action}); err != nil {
		t.Fatal(err)
	}
	if got := reopened.MenuStatus(ctx); got.AtLogin != restart || got.Service != "active" || !got.Paused {
		t.Fatal("login change lost live job")
	}
	after, err := daemon.LoadRecord(cfg.ProfileDir)
	if err != nil || after == nil || before.SessionID != after.SessionID {
		t.Fatal("reopening replaced the daemon")
	}
	if restart {
		testLoadedRestart(t, ctx, s, m, domain)
	} else {
		terminateLoadedJob(t, ctx, reopened, m, domain)
	}
	if err := s.StopForConnection(ctx, "stale"); err == nil {
		t.Fatal("stale connection stopped the service")
	}
	if restart {
		err = s.StopAgent(ctx)
	} else {
		err = s.StopForConnection(ctx, view.ConnectionKey)
	}
	if err != nil {
		t.Fatal(err)
	}
	stopped = true
	if got := reopened.MenuStatus(ctx); got.CanUnload || got.Service != "inactive" {
		t.Fatal("unloaded job offered stop")
	}
	record, err := daemon.LoadRecord(cfg.ProfileDir)
	if err != nil || record == nil || record.Phase != "stopped" {
		t.Fatalf("shutdown record: %v %v", record, err)
	}
}

func terminateLoadedJob(t *testing.T, ctx context.Context, s *Setup, m *launchManager, domain string) {
	t.Helper()
	target := domain + "/com.torfstack.groved." + m.instance
	if err := exec.CommandContext(ctx, "/bin/launchctl", "kill", "SIGTERM", target).Run(); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(10 * time.Second)
	for s.Status(ctx).Service != "inactive" {
		if time.Now().After(deadline) {
			t.Fatal("did not observe stopped job")
		}
		time.Sleep(100 * time.Millisecond)
	}
	if got := s.MenuStatus(ctx); !got.CanUnload || got.Sync.Owner != "inactive" {
		t.Fatal("missing recovery after termination")
	}
}

func testLoadedRestart(t *testing.T, ctx context.Context, s *Setup, m *launchManager, domain string) {
	t.Helper()
	terminateLoadedJob(t, ctx, s, m, domain)
	if err := s.Retry(ctx); err != nil {
		t.Fatal(err)
	}
	if view := s.Status(ctx); view.Service != "active" || !view.Paused {
		t.Fatal("did not restart paused daemon")
	}
}
