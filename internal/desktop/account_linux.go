package desktop

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/torfstack/grove/internal/auth"
	"github.com/torfstack/grove/internal/daemon"
	"github.com/torfstack/grove/internal/drive"
	"github.com/torfstack/grove/internal/privatefs"
	"github.com/torfstack/grove/internal/syncengine"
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

func (s *Setup) Disconnect(ctx context.Context, reviewed Account, confirmed bool) error {
	return s.detach(ctx, reviewed, confirmed, false)
}

func (s *Setup) Reset(ctx context.Context, reviewed Account, confirmed bool) error {
	return s.detach(ctx, reviewed, confirmed, true)
}

func (s *Setup) detach(ctx context.Context, reviewed Account, confirmed, reset bool) (err error) {
	if !confirmed {
		return errors.New("confirm disconnection first")
	}
	lock, err := privatefs.Acquire(filepath.Join(s.dir, "setup.lock"))
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, lock.Close()) }()
	saved, err := s.readRecord()
	m, ok := s.manager.(*Systemd)
	if err != nil || !ok || (!saved.Complete && !saved.Disconnecting) {
		return errors.New("no configured desktop account")
	}
	if saved.Disconnecting && reset != (saved.ResetKey != "") {
		return errors.New("finish the pending account action first")
	}
	if reset && (reviewed.ConnectionKey != connectionKey(saved) || !s.boundFolderPaths(saved) || privatefs.NoSymlinks(s.dir) != nil) {
		return errors.New("cannot verify the connection to reset")
	}
	guard, err := (daemon.Config{ProfileDir: saved.ProfileDir}).LockSettings()
	if err != nil {
		return errors.New("wait for the current sync to finish before disconnecting")
	}
	defer func() { err = errors.Join(err, guard.Close()) }()
	path := s.token(saved)
	binding := syncengine.Binding{RemoteRoot: saved.Request.RootID, LocalDir: saved.Request.Destination, TokenFile: path}
	var retirement *syncengine.ResetLease
	if reset {
		retirement, err = s.engine.LockForReset(ctx, saved.ProfileDir, saved.RegistryDir, binding, reviewed.ConnectionKey, saved.Disconnecting)
		if err != nil {
			return err
		}
		defer func() { err = errors.Join(err, retirement.Close()) }()
		if err = verifyResetFiles(m, saved); err != nil {
			return err
		}
	} else {
		profile, lockErr := s.engine.LockForDisconnect(ctx, saved.ProfileDir, binding)
		if lockErr != nil {
			return lockErr
		}
		defer func() { err = errors.Join(err, profile.Close()) }()
	}
	token, err := s.stopForDetach(ctx, m, saved, reviewed)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, token.Close()) }()
	return s.finishDetach(ctx, m, saved, retirement)
}

func (s *Setup) stopForDetach(ctx context.Context, m *Systemd, saved record, reviewed Account) (io.Closer, error) {
	if saved.Disconnecting {
		return privatefs.Acquire(s.token(saved) + ".lock")
	}
	current, token, err := s.openAccount(ctx, saved)
	if err != nil {
		return nil, err
	}
	if err = m.stopReviewedAccount(ctx, saved, reviewed, current); err != nil {
		return nil, errors.Join(err, token.Close())
	}
	return token, nil
}

func (s *Setup) finishDetach(ctx context.Context, m *Systemd, saved record, reset *syncengine.ResetLease) (err error) {
	lease, err := privatefs.AcquireLease(filepath.Join(saved.ProfileDir, "daemon.lock"))
	if err != nil {
		return errors.New("background sync has not stopped")
	}
	defer func() { err = errors.Join(err, lease.Close()) }()
	if reset == nil || !reset.Retired() {
		if err = m.verifyStopped(ctx); err != nil {
			return err
		}
		if err = s.recordDetach(saved, reset != nil); err != nil {
			return err
		}
		if err = s.removeStoppedAccount(ctx, m, saved, s.token(saved)); err != nil {
			return err
		}
	}
	if reset != nil {
		if err = s.finishReset(ctx, m, saved, reset); err != nil {
			return err
		}
	}
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return errors.New("cannot create new desktop connection")
	}
	return privatefs.WriteJSON(s.recordPath(), record{Generation: hex.EncodeToString(id[:]), RegistryDir: saved.RegistryDir})
}

func (s *Setup) recordDetach(saved record, reset bool) error {
	if saved.Disconnecting {
		return nil
	}
	saved.Complete = false
	saved.Disconnecting = true
	if reset {
		saved.ResetKey = connectionKey(saved)
	}
	return privatefs.WriteJSON(s.recordPath(), saved)
}

func (m *Systemd) stopReviewedAccount(ctx context.Context, saved record, reviewed, current Account) error {
	if reviewed != current {
		return errors.New("account changed, review before disconnecting")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return m.stopAccount(ctx, saved)
}

func (s *Setup) removeStoppedAccount(ctx context.Context, m *Systemd, saved record, path string) error {
	if _, err := os.Lstat(m.configPath); !errors.Is(err, os.ErrNotExist) {
		cfg, loadErr := daemon.LoadConfig(m.configPath)
		if loadErr != nil || !cfg.Desktop || cfg.ProfileDir != saved.ProfileDir || cfg.RegistryDir != saved.RegistryDir || !m.matchesFiles(saved.ProfileDir, saved.RegistryDir, cfg.Mode) {
			return errors.New("cannot verify stopped service configuration")
		}
	}
	if err := removeAccountFile(m.configPath); err != nil {
		return err
	}
	if err := auth.RemoveNative(ctx, path); err != nil {
		return err
	}
	return removeAccountFile(path)
}

func (m *Systemd) stopAccount(ctx context.Context, saved record) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cfg, login, err := m.settings(ctx, saved)
	if err != nil {
		return err
	}
	state, err := m.State(ctx, saved.ProfileDir, saved.RegistryDir, cfg.Mode)
	if err != nil {
		return err
	}
	switch state {
	case "active":
		if _, err = m.command(ctx, "stop", filepath.Base(m.unitPath)); err != nil {
			return err
		}
	case "inactive", "failed":
	default:
		return errors.New("wait for the service to finish changing state")
	}
	return m.setLogin(ctx, login, false)
}

func (m *Systemd) verifyStopped(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	unit, err := m.properties(ctx)
	if err != nil || !m.stopped(unit) {
		return errors.New("cannot verify sync stopped and login disabled")
	}
	return nil
}

func (m *Systemd) stopped(unit map[string]string) bool {
	return m.matches(unit) && unit["UnitFileState"] == "disabled" && unit["MainPID"] == "0" &&
		(unit["ActiveState"] == "inactive" || unit["ActiveState"] == "failed")
}

func removeAccountFile(path string) error {
	info, err := os.Lstat(path)
	if !errors.Is(err, os.ErrNotExist) {
		if err != nil || !info.Mode().IsRegular() || os.Remove(path) != nil {
			return errors.New("could not clear desktop account, retry disconnect")
		}
	}
	dir, err := os.Open(filepath.Dir(path))
	if err != nil {
		return errors.New("cannot verify account directory")
	}
	return errors.Join(dir.Sync(), dir.Close())
}
