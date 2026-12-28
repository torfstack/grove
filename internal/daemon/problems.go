package daemon

import (
	"errors"
	"net"
	"os"

	"github.com/torfstack/grove/internal/auth"
	"github.com/torfstack/grove/internal/drive"
	"github.com/torfstack/grove/internal/syncengine"
)

// Zero clears an alert. A new generation lets the notification worker
// recognize recurrence even if it missed an intermediate healthy snapshot.
type Problems struct {
	Failure, Conflicts uint64
	Authorization      bool
}

type problemTracker struct {
	current    Problems
	generation uint64
	conflicts  map[string]bool
}

func (p *problemTracker) update(r Record, profile syncengine.ProfileSummary, inspectErr error) Problems {
	switch r.Outcome {
	case "failed":
		authorization := r.Reason == "authentication_required"
		if p.current.Failure == 0 || p.current.Authorization != authorization {
			p.generation++
			p.current.Failure = p.generation
			p.current.Authorization = authorization
		}
	case "completed":
		p.current.Failure = 0
		p.current.Authorization = false
	}
	if inspectErr == nil {
		next := make(map[string]bool, len(profile.ConflictIDs))
		added := false
		for _, id := range profile.ConflictIDs {
			next[id] = true
			if !p.conflicts[id] {
				added = true
			}
		}
		p.conflicts = next
		if profile.ConflictCount == 0 {
			p.current.Conflicts = 0
		} else if added || p.current.Conflicts == 0 {
			p.generation++
			p.current.Conflicts = p.generation
		}
	}
	return p.current
}

func desktopFailureReason(err error) string {
	var dns *net.DNSError
	var op *net.OpError
	var network net.Error
	switch {
	case auth.AuthorizationProblem(err), errors.Is(err, drive.ErrUnauthorized):
		return "authentication_required"
	case errors.Is(err, drive.ErrPermission):
		return "drive_permission_denied"
	case errors.As(err, &dns), errors.As(err, &op):
		return "connection_failed"
	case errors.As(err, &network) && network.Timeout():
		return "sync_timeout"
	case errors.Is(err, os.ErrPermission):
		return "local_permission_denied"
	default:
		return "sync_failed"
	}
}
