//go:build linux || darwin

package desktop

import (
	"context"
	"errors"
	"io"
	"time"

	"github.com/torfstack/grove/internal/auth"
	"github.com/torfstack/grove/internal/drive"
	"github.com/torfstack/grove/internal/privatefs"
)

type Account struct {
	ConnectionKey string
	Email         string
	Destination   string
	Generation    string
}

// Keep the token lease through confirmation. A revoked grant must still
// allow the user to disconnect the explicitly identified local profile.
func (s *Setup) openAccount(ctx context.Context, saved record) (Account, io.Closer, error) {
	view := Account{ConnectionKey: connectionKey(saved), Destination: saved.Request.Destination, Generation: saved.Generation}
	path := s.token(saved)
	session, err := auth.OpenSession(ctx, path, "read-only")
	if errors.Is(err, privatefs.ErrLocked) {
		return Account{}, nil, err
	}
	if err != nil {
		lock, lockErr := privatefs.Acquire(path + ".lock")
		if lockErr != nil {
			return Account{}, nil, lockErr
		}
		return view, lock, nil
	}
	lookup, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	email, err := drive.NewClient(session.HTTPClient, drive.ClientOptions{}).AccountEmail(lookup)
	if err == nil {
		view.Email = email
	}
	return view, session, nil
}

func (s *Setup) Account(ctx context.Context) (Account, error) {
	saved, err := s.readRecord()
	if err != nil || !saved.Complete {
		return Account{}, errors.New("complete desktop setup first")
	}
	deadline := time.Now().Add(2 * time.Second)
	for {
		if err := ctx.Err(); err != nil {
			return Account{}, err
		}
		view, lock, err := s.openAccount(ctx, saved)
		if err == nil {
			return view, errors.Join(ctx.Err(), lock.Close())
		}
		if !errors.Is(err, privatefs.ErrLocked) {
			return Account{}, err
		}
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return Account{}, errors.New("account is busy. Wait a moment and try again")
		}
		select {
		case <-ctx.Done():
			return Account{}, ctx.Err()
		case <-time.After(min(100*time.Millisecond, remaining)):
		}
		current, err := s.readRecord()
		if err != nil || !current.Complete || connectionKey(current) != connectionKey(saved) {
			return Account{}, errors.New("desktop connection changed. Reopen Settings and try again")
		}
	}
}
