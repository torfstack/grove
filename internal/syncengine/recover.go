package syncengine

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
)

func (e *executor) recover(ctx context.Context, snapshot Snapshot) error {
	if e.state.Transaction != nil {
		var err error
		switch e.state.Transaction.Operation.Kind {
		case OpMove:
			err = e.recoverMove(ctx)
		case OpTrash:
			err = e.recoverTrash(ctx)
		case OpReplace:
			err = e.recoverReplace(ctx)
		case OpUpload, OpCreate:
			err = e.replay().recoverUpload(ctx)
		default:
			return errors.New("unsupported pending operation")
		}
		if errors.Is(err, errPendingRemoteChanged) && e.state.Transaction == nil {
			return nil
		}
		return err
	}
	return e.downloads().recoverPending(ctx, snapshot)
}

func (e *downloadPublisher) recoverPending(ctx context.Context, snapshot Snapshot) error {
	p := e.snapshot().Pending
	if p == nil {
		return nil
	}
	remoteErr := validatePendingRemote(snapshot, p)
	if remoteErr != nil && !e.shared {
		return remoteErr
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := rootPath(e.root, p.Entry.Path); err != nil {
		return err
	}
	info, err := e.root.Lstat(p.Entry.Path)
	if err == nil {
		if remoteErr != nil {
			return remoteErr
		}
		return e.finishPending(ctx, p, info)
	}
	if !errors.Is(err, os.ErrNotExist) {
		return errors.New("cannot inspect pending destination")
	}
	// An unpublished shared download can be discarded on a changed listing.
	// Only the recorded temporary file is eligible for cleanup.
	if err = e.removeTemp(ctx, p.TempPath, p.TempIdentity, p.VerifiedSHA256, p.Entry.Remote.Size); err != nil {
		return err
	}
	next := e.snapshot()
	next.Pending = nil
	return e.persist(next)
}

func validatePendingRemote(snapshot Snapshot, p *Pending) error {
	var current *Entry
	for _, entry := range snapshot.Entries {
		if entry.Remote.ID == p.Entry.Remote.ID {
			matched := entry
			current = &matched
			break
		}
	}
	expected := Completed{Path: p.Entry.Path, RemoteID: p.Entry.Remote.ID, Version: p.Entry.Remote.Version, MD5: p.Entry.Remote.MD5, Kind: entryKind(p.Entry), Size: p.Entry.Remote.Size}
	if current == nil || current.Path != p.Entry.Path {
		return fmt.Errorf("initial download recovery: %w (identity_path=false)", errPendingRemoteChanged)
	}
	if entryKind(p.Entry) == "file" {
		if err := validateMedia(p.Entry.Remote, current.Remote, snapshot.shared); err != nil {
			return fmt.Errorf("initial download recovery: %w", err)
		}
	} else if !same(*current, expected) {
		return errors.New("pending remote entry changed; initial sync cannot resume")
	}
	return nil

}

func (e *downloadPublisher) finishPending(ctx context.Context, p *Pending, info os.FileInfo) error {
	if entryKind(p.Entry) == "folder" {
		if !info.IsDir() {
			return errors.New("pending directory conflicts with local entry")
		}
		if err := e.parentSync(p.Entry.Path); err != nil {
			return err
		}
		return e.finish(p.Entry, "")
	}
	if p.Phase != "verified" || p.VerifiedSHA256 == "" || !info.Mode().IsRegular() || info.Size() != p.Entry.Remote.Size {
		return errors.New("pending final file is unverified or conflicting")
	}
	f, err := e.root.Open(p.Entry.Path)
	if err != nil {
		return errors.New("cannot inspect pending file")
	}
	if p.TempPath == "" && p.TempIdentity != nil {
		opened, statErr := f.Stat()
		id, idErr := fileIdentity(info)
		if statErr != nil || !os.SameFile(info, opened) || idErr != nil || id != *p.TempIdentity {
			_ = f.Close()
			return errors.New("published download identity changed")
		}
	}
	hash := sha256.New()
	_, readErr := io.Copy(hash, f)
	closeErr := f.Close()
	if readErr != nil || closeErr != nil || hex.EncodeToString(hash.Sum(nil)) != p.VerifiedSHA256 {
		return errors.New("pending final file content mismatch")
	}
	if err := e.removeTemp(ctx, p.TempPath, p.TempIdentity, p.VerifiedSHA256, p.Entry.Remote.Size); err != nil {
		return err
	}
	if err := e.parentSync(p.Entry.Path); err != nil {
		return err
	}
	return e.finish(p.Entry, p.VerifiedSHA256)

}
func (e *downloadPublisher) removeTemp(ctx context.Context, path string, identity *FileIdentity, hash string, size int64) error {
	if path == "" {
		return nil
	}
	if err := rootPath(e.root, path); err != nil {
		return err
	}
	info, err := e.root.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil || !info.Mode().IsRegular() {
		return errors.New("temporary file changed type or cannot be inspected")
	}
	if identity != nil {
		actual, err := fileIdentity(info)
		if err != nil || actual != *identity {
			return errors.New("temporary file ownership changed")
		}
	} else {
		return errors.New("temporary file ownership is unconfirmed")
	}
	if hash != "" {
		return e.removeVerified(ctx, path, Completed{Kind: "file", Size: size, SHA256: hash})
	}
	if err := e.root.Remove(path); err != nil {
		return errors.New("cannot remove owned temporary file")
	}
	return e.parentSync(path)
}
