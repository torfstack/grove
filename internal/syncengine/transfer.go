package syncengine

import (
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
)

var errDownloadMismatch = errors.New("download checksum or size mismatch")

func (e *downloadPublisher) stageDownload(ctx context.Context, entry Entry, path string) (string, error) {
	f, err := e.root.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return "", errors.New("cannot create exclusive download file")
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		return "", err
	}
	identity, err := fileIdentity(info)
	if err != nil {
		return "", err
	}
	if err = e.parentSync(path); err != nil {
		return "", err
	}
	next := e.snapshot()
	if next.Pending != nil {
		pending := *next.Pending
		pending.TempIdentity = &identity
		pending.Phase = "downloading"
		next.Pending = &pending
	} else {
		journal := *next.Transaction
		journal.TempIdentity = &identity
		next.Transaction = &journal
	}
	if err = e.persist(next); err != nil {
		empty := sha256.Sum256(nil)
		if cleanupErr := e.removeTemp(ctx, path, &identity, hex.EncodeToString(empty[:]), 0, false); cleanupErr != nil {
			return "", errors.Join(err, cleanupErr)
		}
		return "", err
	}
	hash, err := e.writeDownload(ctx, entry, f)
	if err != nil {
		return "", err
	}
	if err = f.Close(); err != nil {
		return "", errors.New("cannot close downloaded file")
	}
	return hash, nil
}

func (e *downloadPublisher) writeDownload(ctx context.Context, entry Entry, f *os.File) (string, error) {
	md5hash := md5.New()
	sha := sha256.New()
	counter := &countWriter{writer: io.MultiWriter(f, md5hash, sha)}
	buffer, err := e.readMedia(ctx, entry.Remote.ID, counter)
	if err != nil {
		return "", err
	}
	if counter.count != entry.Remote.Size || hex.EncodeToString(md5hash.Sum(nil)) != entry.Remote.MD5 {
		return "", errDownloadMismatch
	}
	if err := e.verifyMedia(ctx, entry.Remote, buffer); err != nil {
		return "", fmt.Errorf("download verification: %w", err)
	}
	if err = ctx.Err(); err != nil {
		return "", err
	}
	if err = f.Sync(); err != nil {
		return "", errors.New("cannot sync downloaded file")
	}
	return hex.EncodeToString(sha.Sum(nil)), nil
}
