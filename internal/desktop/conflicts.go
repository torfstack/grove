//go:build linux || darwin

package desktop

import (
	"context"
	"errors"

	"github.com/torfstack/grove/internal/syncengine"
)

type Resolution struct {
	ID        string
	Side      syncengine.ConflictSide
	Ordinal   int
	Confirmed bool
}

type ConflictReview struct {
	Detail       syncengine.ConflictDetail
	Deletion     bool
	LocalAllowed bool
	Pending      bool
	DrivePaths   []string
}

func profileOptions(saved record, token string) syncengine.Options {
	return syncengine.Options{ProfileDir: saved.ProfileDir, LocalDir: saved.Request.Destination, RemoteRoot: saved.Request.RootID, TokenFile: token}
}

func (s *Setup) Conflicts(ctx context.Context) ([]ConflictReview, error) {
	saved, err := s.readRecord()
	if err != nil || !saved.Complete {
		return nil, errors.New("complete desktop setup first")
	}
	conflicts, err := s.engine.ListConflicts(ctx, profileOptions(saved, s.token(saved)))
	if err != nil {
		return nil, err
	}
	reviews := make([]ConflictReview, 0, len(conflicts))
	for _, c := range conflicts {
		review := ConflictReview{Detail: c.Detail(), Deletion: c.Deletion, LocalAllowed: c.Deletion || c.Baseline.RemoteID != "", Pending: c.SelectedSide != ""}
		for _, entry := range c.DeletionRemoteSubtree {
			review.DrivePaths = append(review.DrivePaths, entry.Path)
		}
		reviews = append(reviews, review)
	}
	return reviews, nil
}
