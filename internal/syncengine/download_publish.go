package syncengine

import (
	"context"
	"errors"
	"os"
	"path/filepath"
)

func (e *downloadPublisher) populate(ctx context.Context, op Operation) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	entry := op.Entry
	if err := rootPath(e.root, entry.Path); err != nil {
		return err
	}
	if _, err := e.root.Lstat(entry.Path); !errors.Is(err, os.ErrNotExist) {
		return errors.New("destination already exists or cannot be inspected")
	}
	if e.anonymous && op.Kind == OpDownload && len(op.Before) == 0 && entry.Remote.Size >= 0 && entry.Remote.Size <= maxBufferedFile {
		handled, err := e.anonymousDownload(ctx, entry)
		if handled || err != nil {
			return err
		}
		if err := e.flushCompletion(); err != nil {
			return err
		}
		e.anonymous = false
	}
	p := &Pending{Entry: entry, Phase: "intent", SelectionRevision: e.snapshot().selectionRevision()}
	if op.Kind == OpDownload {
		if len(op.Before) == 1 {
			p.RestoreBaseline = &op.Before[0]
		}
		id := nonce()
		if id == "" {
			return errors.New("cannot create transfer identity")
		}
		p.TempPath = filepath.Join(filepath.Dir(entry.Path), ".grove-download-"+id)
	}
	next := e.snapshot()
	next.Pending = p
	if err := e.persist(next); err != nil {
		return err
	}
	if op.Kind == OpMkdir {
		if err := e.root.Mkdir(entry.Path, 0700); err != nil {
			return errors.New("cannot create destination directory")
		}
		if err := e.parentSync(entry.Path); err != nil {
			return err
		}
		return e.finish(entry, "")
	}
	if op.Kind != OpDownload {
		return errors.New("unknown sync operation")
	}
	return e.publishDownload(ctx, entry, p)
}

func (e *downloadPublisher) publishDownload(ctx context.Context, entry Entry, p *Pending) error {
	hash, err := e.stageDownload(ctx, entry, p.TempPath)
	if err != nil {
		return err
	}
	next := e.snapshot()
	verified := *next.Pending
	verified.VerifiedSHA256 = hash
	verified.Phase = "verified"
	next.Pending = &verified
	if err = e.persist(next); err != nil {
		return err
	}
	if err = rootPath(e.root, entry.Path); err != nil {
		return err
	}
	if err = publish(e.root, p.TempPath, entry.Path); err != nil {
		return err
	}
	if err = e.parentSync(entry.Path); err != nil {
		return err
	}
	return e.finish(entry, hash)

}
