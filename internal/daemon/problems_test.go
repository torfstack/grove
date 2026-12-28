package daemon

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/torfstack/grove/internal/drive"
	"github.com/torfstack/grove/internal/syncengine"
)

func TestProblemRecurrence(t *testing.T) {
	var tracker problemTracker
	conflict := syncengine.ProfileSummary{ConflictCount: 1, ConflictIDs: []string{"private-id"}, ConflictPaths: []string{"private-path"}}
	failure := Record{Outcome: "failed", Reason: "authentication_required"}
	initial := tracker.update(failure, conflict, nil)
	if !initial.Authorization || initial.Failure == 0 || initial.Conflicts == 0 || failure.Reason != "authentication_required" {
		t.Fatal("missing problem")
	}
	if repeat := tracker.update(failure, conflict, nil); repeat != initial {
		t.Fatal("repeated failure")
	}
	if busy := tracker.update(Record{Outcome: "busy"}, syncengine.ProfileSummary{}, errors.New("locked")); busy != initial {
		t.Fatal("lost problems during busy profile")
	}
	changed := tracker.update(Record{Outcome: "failed", Reason: "sync_failed"}, conflict, nil)
	if changed.Authorization || changed.Failure == initial.Failure || changed.Conflicts != initial.Conflicts {
		t.Fatal("failure type did not change")
	}
	conflict.ConflictIDs = []string{"other-id"}
	next := tracker.update(Record{Outcome: "completed"}, conflict, nil)
	if next.Failure != 0 || next.Conflicts == initial.Conflicts {
		t.Fatal("new conflict missed")
	}
	if tracker.update(Record{Outcome: "completed"}, syncengine.ProfileSummary{}, nil) != (Problems{}) {
		t.Fatal("did not clear")
	}
	if again := tracker.update(failure, conflict, nil); again.Failure == initial.Failure || again.Conflicts == next.Conflicts {
		t.Fatal("recurrence suppressed")
	}
}

func TestDesktopDiagnostics(t *testing.T) {
	now := time.Now().UTC()
	for _, tc := range []struct {
		cause error
		want  string
	}{
		{drive.ErrUnauthorized, "authentication_required"},
		{drive.ErrPermission, "drive_permission_denied"},
		{&os.PathError{Path: "PRIVATE", Err: os.ErrPermission}, "local_permission_denied"},
		{&net.DNSError{Name: "PRIVATE"}, "connection_failed"},
		{&net.OpError{Op: "dial", Err: errors.New("PRIVATE")}, "connection_failed"},
		{context.DeadlineExceeded, "sync_timeout"},
		{&net.DNSError{Name: "PRIVATE", IsTimeout: true}, "sync_timeout"},
		{&net.OpError{Op: "read", Err: os.ErrDeadlineExceeded}, "sync_timeout"},
		{errors.New("permission denied"), "sync_failed"},
	} {
		err := errors.Join(errors.New("PRIVATE token, Drive ID and content"), tc.cause)
		r := Record{Version: 1, SessionID: "test", Mode: ModeDownload, Interval: time.Minute, Phase: "waiting", UpdatedAt: now, AttemptStartedAt: &now, AttemptFinishedAt: &now, NextAttemptAt: &now, Outcome: "failed", Reason: desktopFailureReason(err)}
		raw, marshalErr := json.Marshal(r)
		if marshalErr != nil || strings.Contains(string(raw), "PRIVATE") || !validRecord(r) || r.Reason != tc.want {
			t.Errorf("wrong or unsafe diagnostic for %s", tc.want)
		}
		r.Reason = "PRIVATE"
		if validRecord(r) {
			t.Fatal("unrecognized failure accepted")
		}
		recordAttempt(&r, syncengine.Result{}, nil, nil)
		if r.Reason != "" || !validRecord(r) {
			t.Fatal("failure persisted after success")
		}
	}
}
