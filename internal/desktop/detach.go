//go:build linux || darwin

package desktop

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"

	"github.com/torfstack/grove/internal/auth"
	"github.com/torfstack/grove/internal/daemon"
	"github.com/torfstack/grove/internal/privatefs"
	"github.com/torfstack/grove/internal/syncengine"
)

type detachManager interface {
	checkRemoval(record) error
	stopAccount(context.Context, record) error
	verifyStopped(context.Context, record) error
	removeConfig(record) error
	configuration() string
	removeResetUnit(context.Context, record) error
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
	m, ok := s.manager.(detachManager)
	if err != nil || !ok || (!saved.Complete && !saved.Disconnecting) {
		return errors.New("no configured desktop account")
	}
	if err := m.checkRemoval(saved); err != nil {
		return err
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

func (s *Setup) stopForDetach(ctx context.Context, m detachManager, saved record, reviewed Account) (io.Closer, error) {
	if saved.Disconnecting {
		return privatefs.Acquire(s.token(saved) + ".lock")
	}
	current, token, err := s.openAccount(ctx, saved)
	if err != nil {
		return nil, err
	}
	if err = stopReviewedAccount(ctx, m, saved, reviewed, current); err != nil {
		return nil, errors.Join(err, token.Close())
	}
	return token, nil
}

func (s *Setup) finishDetach(ctx context.Context, m detachManager, saved record, reset *syncengine.ResetLease) (err error) {
	lease, err := privatefs.AcquireLease(filepath.Join(saved.ProfileDir, "daemon.lock"))
	if err != nil {
		return errors.New("background sync has not stopped")
	}
	defer func() { err = errors.Join(err, lease.Close()) }()
	if reset == nil || !reset.Retired() {
		if err = m.verifyStopped(ctx, saved); err != nil {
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

func stopReviewedAccount(ctx context.Context, m detachManager, saved record, reviewed, current Account) error {
	if reviewed != current {
		return errors.New("account changed, review before disconnecting")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return m.stopAccount(ctx, saved)
}

func (s *Setup) removeStoppedAccount(ctx context.Context, m detachManager, saved record, path string) error {
	if err := m.removeConfig(saved); err != nil {
		return err
	}
	if err := auth.RemoveNative(ctx, path); err != nil {
		return err
	}
	return removeAccountFile(path)
}

func removeAccountFile(path string) error {
	info, err := os.Lstat(path)
	if !errors.Is(err, os.ErrNotExist) {
		if err != nil || !info.Mode().IsRegular() || os.Remove(path) != nil {
			return errors.New("could not clear desktop account, retry disconnect")
		}
	}
	return syncAccountDirectory(path)
}

func syncAccountDirectory(path string) error {
	dir, err := os.Open(filepath.Dir(path))
	if err != nil {
		return errors.New("cannot verify account directory")
	}
	return errors.Join(dir.Sync(), dir.Close())
}
