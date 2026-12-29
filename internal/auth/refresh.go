package auth

import (
	"errors"
	"golang.org/x/oauth2"
	"sync"
)

type persistentSource struct {
	mu     sync.Mutex
	source oauth2.TokenSource
	record Record
	path   string
	save   func(string, Record) error
}

func (s *persistentSource) Token() (*oauth2.Token, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	token, err := s.source.Token()
	if err != nil {
		return nil, refreshError{cause: err}
	}
	refreshed := *token
	if refreshed.RefreshToken == "" {
		refreshed.RefreshToken = s.record.Token.RefreshToken
	}
	previous := s.record.Token
	if refreshed.AccessToken != previous.AccessToken || refreshed.RefreshToken != previous.RefreshToken || !refreshed.Expiry.Equal(previous.Expiry) {
		next := s.record
		next.Token = &refreshed
		if err := s.save(s.path, next); err != nil {
			return nil, errors.New("cannot persist refreshed authentication")
		}
		s.record = next
	}
	return &refreshed, nil
}

type refreshError struct{ cause error }

func (e refreshError) Error() string {
	return "cannot refresh authentication; run grove auth if authorization expired"
}
func (e refreshError) Unwrap() error { return e.cause }
