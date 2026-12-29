package syncengine

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

// An unnamed inode disappears on close until linkat publishes it. Only the
// verified state needs to be durable before the destination becomes visible.
func (e *downloadPublisher) anonymousDownload(ctx context.Context, entry Entry) (bool, error) {
	return e.stageAnonymous(ctx, entry, unix.Linkat)
}

func (e *downloadPublisher) stageAnonymous(ctx context.Context, entry Entry, link func(int, string, int, string, int) error) (bool, error) {
	parent := filepath.Dir(entry.Path)
	dir, err := e.root.Open(parent)
	if err != nil {
		return false, err
	}
	fd, err := unix.Openat(int(dir.Fd()), ".", unix.O_TMPFILE|unix.O_WRONLY|unix.O_CLOEXEC, 0600)
	_ = dir.Close()
	if err != nil {
		if unsupportedAnonymous(err) || errors.Is(err, unix.EISDIR) {
			return false, nil
		}
		return false, err
	}
	f := os.NewFile(uintptr(fd), "anonymous download")
	defer func() { _ = f.Close() }()
	hash, err := e.writeDownload(ctx, entry, f)
	if err != nil {
		return false, err
	}
	info, err := f.Stat()
	if err != nil {
		return false, err
	}
	identity, err := fileIdentity(info)
	if err != nil {
		return false, err
	}
	next := e.snapshot()
	next.Pending = &Pending{Entry: entry, Phase: "verified", VerifiedSHA256: hash, TempIdentity: &identity, SelectionRevision: next.selectionRevision()}
	if err = e.persist(next); err != nil {
		return false, err
	}
	if err = ctx.Err(); err != nil {
		return false, err
	}
	if err = rootPath(e.root, entry.Path); err != nil {
		return false, err
	}
	target, err := e.root.Open(parent)
	if err != nil {
		return false, err
	}
	defer func() { _ = target.Close() }()
	err = link(int(f.Fd()), "", int(target.Fd()), filepath.Base(entry.Path), unix.AT_EMPTY_PATH)
	if err != nil {
		// Older kernels may allow O_TMPFILE but require privileges for AT_EMPTY_PATH.
		if unsupportedAnonymous(err) || errors.Is(err, unix.ENOENT) {
			next.Pending = nil
			return false, e.persist(next)
		}
		return false, errors.New("cannot publish anonymous download without replacing existing content")
	}
	if err = f.Close(); err != nil {
		return true, err
	}
	if err = target.Sync(); err != nil {
		return true, err
	}
	return true, e.finish(entry, hash)
}

func unsupportedAnonymous(err error) bool {
	return errors.Is(err, unix.EOPNOTSUPP) || errors.Is(err, unix.EINVAL) || errors.Is(err, unix.EPERM) || errors.Is(err, unix.ENOSYS)
}
