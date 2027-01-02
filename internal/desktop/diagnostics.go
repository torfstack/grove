//go:build linux || darwin

package desktop

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"

	"github.com/torfstack/grove/internal/daemon"
)

var packageVersion string

type diagnostics struct {
	Schema                       int
	Version, GoVersion, Platform string
	Stage, Service, Owner        string
	TwoWay, Paused               bool
	Profile                      *profileDiagnostics `json:",omitempty"`
	Last                         *attemptDiagnostics `json:",omitempty"`
}

type profileDiagnostics struct {
	Populated, RecoveryPending bool
	Conflicts                  int
}
type attemptDiagnostics struct {
	Phase, Outcome, Reason string
	Counts                 daemon.OperationCounts
}

func known(value string, allowed ...string) string {
	if slices.Contains(allowed, value) {
		return value
	}
	return "unknown"
}

func Version() string {
	if regexp.MustCompile(`^v?[0-9]+\.[0-9]+\.[0-9]+$`).MatchString(packageVersion) {
		return packageVersion
	}
	return "development"
}

func diagnosticSnapshot(view Status) diagnostics {
	d := diagnostics{Schema: 1, Version: Version(), GoVersion: "unknown", Platform: runtime.GOOS + "/" + runtime.GOARCH,
		Stage:   known(view.Stage, "setup", "ready", "error", "pending", "service", "disconnect", "reset"),
		Service: known(view.Service, "active", "inactive", "failed", "activating", "deactivating"),
		Owner:   known(view.Sync.Owner, "active", "inactive"), TwoWay: view.TwoWay, Paused: view.Paused}
	if regexp.MustCompile(`^go[0-9]+\.[0-9]+(\.[0-9]+)?$`).MatchString(runtime.Version()) {
		d.GoVersion = runtime.Version()
	}
	if p := view.Sync.Profile; p != nil {
		d.Profile = &profileDiagnostics{p.PopulationComplete, p.RecoveryPending, p.ConflictCount}
	}
	if last := view.Sync.LastRecorded; last != nil {
		d.Last = &attemptDiagnostics{
			Phase:   known(last.Phase, "starting", "syncing", "waiting", "paused", "stopping", "stopped"),
			Outcome: known(last.Outcome, "completed", "failed", "cancelled", "busy", "never"),
			Reason:  known(last.Reason, "", "resource_busy", "cancelled", "authentication_required", "sync_timeout", "connection_failed", "drive_permission_denied", "local_permission_denied", "sync_failed"),
			Counts:  last.Counts,
		}
	}
	return d
}

func (s *Setup) ExportDiagnostics(ctx context.Context) (string, error) {
	view := s.Status(ctx)
	if err := ctx.Err(); err != nil {
		return "", err
	}
	return saveDiagnostics(s.dir, diagnosticSnapshot(view))
}

func saveDiagnostics(dir string, data diagnostics) (string, error) {
	failure := errors.New("cannot save diagnostics in the account configuration directory")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", failure
	}
	resolved, err := filepath.EvalSymlinks(dir)
	if err != nil || resolved != dir {
		return "", failure
	}
	f, err := os.CreateTemp(dir, "grove-diagnostics-*.json")
	if err != nil {
		return "", failure
	}
	name := f.Name()
	encoder := json.NewEncoder(f)
	encoder.SetIndent("", "  ")
	err = encoder.Encode(data)
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err != nil || closeErr != nil {
		_ = os.Remove(name)
		return "", failure
	}
	return name, nil
}
