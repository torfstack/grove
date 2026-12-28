package desktop

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/torfstack/grove/internal/daemon"
)

func TestPrivateDiagnostics(t *testing.T) {
	const secret = "SENSITIVE@example.invalid/token/drive-id/content"
	view := Status{Stage: "ready", Service: secret, Destination: secret, Message: secret, RecoveryPath: secret, ConflictPaths: []string{secret}, Draft: &Request{RootID: secret},
		Sync: daemon.StatusReport{Owner: secret, Profile: &daemon.ProfileView{ConflictPaths: []string{secret}, RecoveryPath: secret, ConflictCount: 2, RecoveryPending: true}, LastRecorded: &daemon.Observation{Outcome: "failed", Reason: secret, Phase: secret, Interval: secret, Counts: daemon.OperationCounts{Downloaded: 3}}}}
	dir := t.TempDir()
	data := diagnosticSnapshot(view)
	path, err := saveDiagnostics(dir, data)
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0600 || filepath.Dir(path) != dir {
		t.Fatal("non-private export")
	}
	raw, err := os.ReadFile(path)
	if err != nil || strings.Contains(string(raw), "SENSITIVE") {
		t.Fatal("unsafe export")
	}
	var report diagnostics
	if err := json.Unmarshal(raw, &report); err != nil || report.Profile == nil || report.Last == nil || !report.Profile.RecoveryPending || report.Profile.Conflicts != 2 || report.Last.Counts.Downloaded != 3 || report.Last.Reason != "unknown" || report.Last.Outcome != "failed" {
		t.Fatal("missing diagnostic context")
	}
	next, err := saveDiagnostics(dir, diagnosticSnapshot(Status{}))
	if err != nil || next == path {
		t.Fatal("overwrote prior report")
	}
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(dir, link); err != nil {
		t.Fatal(err)
	}
	if _, err := saveDiagnostics(link, data); err == nil {
		t.Fatal("followed redirected export directory")
	}
}

func TestDiagnosticStatesAndVersion(t *testing.T) {
	previous := packageVersion
	t.Cleanup(func() { packageVersion = previous })
	packageVersion = "0.1.2"
	for _, attempt := range []daemon.Observation{
		{Phase: "paused", Outcome: "busy", Reason: "resource_busy"},
		{Phase: "stopping", Outcome: "cancelled", Reason: "cancelled"},
		{Phase: "starting", Outcome: "never"},
	} {
		d := diagnosticSnapshot(Status{Sync: daemon.StatusReport{LastRecorded: &attempt}})
		if d.Version != "0.1.2" || d.Last.Phase != attempt.Phase || d.Last.Outcome != attempt.Outcome || d.Last.Reason != attempt.Reason {
			t.Fatal("diagnostic state lost")
		}
	}
	packageVersion = "unexpected/private"
	if diagnosticSnapshot(Status{}).Version != "development" {
		t.Fatal("unrecognized version exported")
	}
}
