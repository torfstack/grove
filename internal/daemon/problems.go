package daemon

import (
	"errors"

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

func (p *problemTracker) update(r *Record, runErr error, profile syncengine.ProfileSummary, inspectErr error) Problems {
	switch r.Outcome {
	case "failed":
		authorization := auth.AuthorizationProblem(runErr) || errors.Is(runErr, drive.ErrUnauthorized)
		if authorization {
			r.Reason = "authentication_required"
		}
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
