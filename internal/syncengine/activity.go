package syncengine

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/torfstack/grove/internal/drive"
	"github.com/torfstack/grove/internal/privatefs"
)

const (
	maxEvents    = 160
	maxSkips     = 40
	maxPathBytes = 4096
)

type Activity struct {
	Time      time.Time `json:"time"`
	Path      string    `json:"path"`
	Direction string    `json:"direction"`
	Outcome   string    `json:"outcome"`
	Reason    string    `json:"reason,omitempty"`
}

type history struct {
	Events []Activity `json:"events"`
	Skips  []Activity `json:"skips"`
}

var errActivity = errors.New("recent sync activity is unavailable")

func validActivity(a Activity) bool {
	if a.Time.IsZero() || len(a.Path) > maxPathBytes || !safeRelative(a.Path) {
		return false
	}
	switch a.Direction {
	case "upload", "download", "sync", "recovery", "move", "trash":
	default:
		return false
	}
	switch a.Outcome {
	case "completed", "pending", "interrupted", "skipped", "failed":
	default:
		return false
	}
	switch a.Reason {
	case "", "checksum", "unchanged", "metadata", "conflict", "remote-changed", "missing", "rejected", "permission", "timeout", "unverified", "recovery", "interrupted":
		return true
	}
	return false
}

func readHistory(profile string) (history, error) {
	var h history
	path := filepath.Join(profile, "activity.json")
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return h, nil
	}
	if err != nil || !info.Mode().IsRegular() || info.Size() > 6<<20 || privatefs.ReadJSON(path, &h) != nil || len(h.Events) > maxEvents || len(h.Skips) > maxSkips {
		return history{}, errActivity
	}
	for _, rows := range [][]Activity{h.Events, h.Skips} {
		for _, row := range rows {
			if !validActivity(row) {
				return history{}, errActivity
			}
		}
	}
	return h, nil
}

func (h *history) interrupt() bool {
	changed := false
	for i, row := range h.Events {
		if row.Outcome == "pending" {
			h.Events[i].Outcome = "interrupted"
			h.Events[i].Reason = "interrupted"
			changed = true
		}
	}
	return changed
}

func RecentActivity(profile string) ([]Activity, error) {
	h, err := readHistory(profile)
	if err != nil {
		return nil, err
	}
	if slices.ContainsFunc(h.Events, func(a Activity) bool { return a.Outcome == "pending" }) {
		held, err := privatefs.ProbeLease(filepath.Join(profile, "profile.lock"))
		if err != nil {
			return nil, errActivity
		}
		if !held {
			h.interrupt()
		}
	}
	rows := append(h.Events, h.Skips...)
	slices.SortStableFunc(rows, func(a, b Activity) int { return b.Time.Compare(a.Time) })
	return rows, nil
}

type activityLog struct {
	history
	path  string
	dirty bool
}

func openActivity(profile string, enabled bool) *activityLog {
	if !enabled {
		return nil
	}
	h, err := readHistory(profile)
	if err != nil {
		return nil
	}
	changed := h.interrupt()
	log := &activityLog{history: h, path: filepath.Join(profile, "activity.json"), dirty: changed}
	log.flush()
	return log
}

// History is advisory. A failed write must never change recovery or sync results.
func (l *activityLog) flush() {
	if l != nil && l.dirty {
		l.dirty = privatefs.WriteExistingJSON(l.path, l.history) != nil
	}
}

func fileActivity(op Operation) Activity {
	a := Activity{Path: op.Entry.Path, Direction: "sync", Outcome: "pending", Time: time.Now().UTC()}
	switch op.Kind {
	case OpCreate, OpUpload:
		if op.Local.Kind == "folder" {
			return Activity{}
		}
		a.Path = op.Local.Path
		a.Direction = "upload"
	case OpDownload, OpReplace:
		a.Direction = "download"
	case OpMove:
		a.Direction = "move"
	case OpTrash:
		a.Direction = "trash"
	case OpConflict:
		if op.Conflict != nil {
			a.Path = op.Conflict.Path
			if op.ResolutionSide == SideLocal && !op.Conflict.Deletion && len(op.Before) == 1 && !unchangedCandidate(op.Before[0], *op.Conflict) {
				a.Direction = "upload"
			}
		}
	case OpSkip:
		a.Outcome = "skipped"
		a.Reason = "unchanged"
	case OpRecord:
		a.Reason = "metadata"
	default:
		return Activity{}
	}
	return a
}

func (l *activityLog) begin(a Activity) func(error, bool) {
	if l == nil || !validActivity(a) {
		return nil
	}
	l.dirty = true
	if a.Outcome == "skipped" {
		l.Skips = slices.DeleteFunc(l.Skips, func(old Activity) bool { return old.Path == a.Path })
		l.Skips = append(l.Skips, a)
		if len(l.Skips) > maxSkips {
			l.Skips = l.Skips[1:]
		}
		return nil
	}
	l.Events = append(l.Events, a)
	if len(l.Events) > maxEvents {
		l.Events = l.Events[1:]
	}
	l.flush()
	return func(err error, conflict bool) {
		a.Time = time.Now().UTC()
		switch {
		case err != nil:
			a.Outcome, a.Reason = "failed", failureReason(err)
			if a.Reason == "interrupted" {
				a.Outcome = "interrupted"
			}
		case a.Reason == "metadata":
			a.Outcome = "skipped"
		case conflict:
			a.Outcome, a.Reason = "skipped", "conflict"
		default:
			a.Outcome = "completed"
		}
		l.Events[len(l.Events)-1] = a
		l.dirty = true
		l.flush()
	}
}

func failureReason(err error) string {
	var recovery *RecoveryError
	switch {
	case errors.Is(err, context.Canceled):
		return "interrupted"
	case errors.Is(err, context.DeadlineExceeded):
		return "timeout"
	case errors.Is(err, errDownloadMismatch):
		return "checksum"
	case errors.Is(err, errPendingRemoteChanged):
		return "remote-changed"
	case errors.Is(err, drive.ErrNotFound):
		return "missing"
	case errors.Is(err, os.ErrPermission), errors.Is(err, drive.ErrPermission):
		return "permission"
	case errors.Is(err, drive.ErrMutationRejected):
		return "rejected"
	case errors.As(err, &recovery), errors.Is(err, errUploadPending):
		return "recovery"
	default:
		return "unverified"
	}
}

func (l *activityLog) recovering(state State) func(error, bool) {
	if l == nil {
		return nil
	}
	var path string
	if j := state.Transaction; j != nil {
		path = j.Operation.Entry.Path
		if path == "" {
			path = j.Operation.Local.Path
		}
	} else if p := state.Pending; p != nil {
		path = p.Entry.Path
	} else {
		return nil
	}
	return l.begin(Activity{Path: path, Time: time.Now().UTC(), Direction: "recovery", Outcome: "pending"})
}

func (l *activityLog) execute(ctx context.Context, e *executor, op Operation) error {
	if l == nil {
		return e.execute(ctx, op)
	}
	a := fileActivity(op)
	finish := l.begin(a)
	err := e.execute(ctx, op)
	if finish != nil {
		conflict := false
		if op.Kind == OpUpload || op.Kind == OpCreate || op.Kind == OpConflict {
			for _, c := range e.state.Conflicts {
				if c.Path == a.Path {
					conflict = true
					break
				}
			}
		}
		finish(err, conflict)
	}
	return err
}
