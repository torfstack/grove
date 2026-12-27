package daemon

import (
	"errors"
	"testing"

	"github.com/torfstack/grove/internal/drive"
	"github.com/torfstack/grove/internal/syncengine"
)

func TestProblemRecurrence(t *testing.T) {
	var tracker problemTracker
	conflict := syncengine.ProfileSummary{ConflictCount: 1, ConflictIDs: []string{"private-id"}, ConflictPaths: []string{"private-path"}}
	failure := Record{Outcome: "failed"}
	initial := tracker.update(&failure, drive.ErrUnauthorized, conflict, nil)
	if !initial.Authorization || initial.Failure == 0 || initial.Conflicts == 0 || failure.Reason != "authentication_required" {
		t.Fatal("missing problem")
	}
	if repeat := tracker.update(&failure, drive.ErrUnauthorized, conflict, nil); repeat != initial {
		t.Fatal("repeated failure")
	}
	if busy := tracker.update(&Record{Outcome: "busy"}, nil, syncengine.ProfileSummary{}, errors.New("locked")); busy != initial {
		t.Fatal("lost problems during busy profile")
	}
	changed := tracker.update(&failure, errors.New("private credentials"), conflict, nil)
	if changed.Authorization || changed.Failure == initial.Failure || changed.Conflicts != initial.Conflicts {
		t.Fatal("failure type did not change")
	}
	conflict.ConflictIDs = []string{"other-id"}
	next := tracker.update(&Record{Outcome: "completed"}, nil, conflict, nil)
	if next.Failure != 0 || next.Conflicts == initial.Conflicts {
		t.Fatal("new conflict missed")
	}
	if tracker.update(&Record{Outcome: "completed"}, nil, syncengine.ProfileSummary{}, nil) != (Problems{}) {
		t.Fatal("did not clear")
	}
	if again := tracker.update(&failure, drive.ErrUnauthorized, conflict, nil); again.Failure == initial.Failure || again.Conflicts == next.Conflicts {
		t.Fatal("recurrence suppressed")
	}
}
