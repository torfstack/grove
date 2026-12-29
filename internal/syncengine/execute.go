package syncengine

import (
	"context"

	"errors"
	"fmt"
	"github.com/torfstack/grove/internal/drive"
	"io"
	"os"
	"path/filepath"
)

type executor struct {
	root          *os.Root
	profileDir    string
	remoteRoot    string
	api           drive.API
	reads         *mediaQueue
	anonymous     bool
	nextRead      *mediaBuffer
	completionDue bool
	mutation      drive.SyncMutationAPI
	resumeUploads bool
	state         *State
	save          func() error
}

func (e *executor) parentSync(path string) error {
	dir, err := e.root.Open(filepath.Dir(path))
	if err != nil {
		return errors.New("cannot open destination parent")
	}
	syncErr := dir.Sync()
	closeErr := dir.Close()
	if syncErr != nil || closeErr != nil {
		return errors.New("cannot sync destination parent")
	}
	return nil
}
func (e *executor) finish(entry Entry, hash string) error {
	next := *e.state
	if before := next.Pending.RestoreBaseline; before != nil {
		if err := applyBaseline(&next, []Completed{*before}, []Completed{completedEntry(entry, hash)}); err != nil {
			return err
		}
	} else {
		next.Completed = append(next.Completed, completedEntry(entry, hash))
	}
	anonymous := next.Pending.TempPath == "" && next.Pending.TempIdentity != nil
	next.Pending = nil
	if anonymous && e.nextRead.readyAndFresh() {
		// The synced file remains recoverable from its verified record until
		// the next verified save atomically includes this completion.
		*e.state = next
		e.completionDue = true
		return nil
	}
	return e.persist(next)
}

func (e *executor) flushCompletion() error {
	if !e.completionDue {
		return nil
	}
	e.completionDue = false
	return e.save()
}

func (e *executor) executeNext(ctx context.Context, activity *activityLog, ops []Operation) error {
	if q := e.reads; q != nil {
		q.fill(ops)
		e.nextRead = nil
		if e.anonymous && len(ops) > 1 && ops[1].Kind == OpDownload {
			e.nextRead = q.pending[ops[1].Entry.Remote.ID]
		}
		if e.completionDue && !q.pending[ops[0].Entry.Remote.ID].readyAndFresh() {
			if err := e.flushCompletion(); err != nil {
				return err
			}
		}
	}
	err := activity.execute(ctx, e, ops[0])
	if err != nil && e.completionDue {
		return errors.Join(err, e.flushCompletion())
	}
	return err
}

func (e *executor) execute(ctx context.Context, op Operation) error {
	switch op.Kind {
	case OpRecord:
		return e.recordMetadata(ctx, op)
	case OpMove:
		return e.move(ctx, op)
	case OpTrash:
		return e.trash(ctx, op)
	case OpReplace:
		return e.replace(ctx, op)
	case OpUpload, OpCreate:
		return e.upload(ctx, op)
	case OpConflict:
		if err := e.recordConflict(ctx, op); err != nil {
			return fmt.Errorf("record conflict: %w", err)
		}
		if op.ResolutionSide == "" {
			return nil
		}
		if err := e.resolveConflictOperation(ctx, op); err != nil {
			return fmt.Errorf("resolve conflict: %w", err)
		}
		return nil
	case OpSkip:
		return nil
	default:
		return e.populate(ctx, op)
	}
}

func (e *executor) recordMetadata(ctx context.Context, op Operation) error {
	if len(op.Before) != 1 {
		return errors.New("invalid metadata update baseline")
	}
	if err := e.requireFile(ctx, op.Entry.Path, op.Before[0]); err != nil {
		return err
	}
	next := *e.state
	if err := applyBaseline(&next, op.Before, []Completed{completedEntry(op.Entry, op.Before[0].SHA256)}); err != nil {
		return err
	}
	return e.persist(next)

}

func (e *executor) populate(ctx context.Context, op Operation) error {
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
	p := &Pending{Entry: entry, Phase: "intent", SelectionRevision: e.state.selectionRevision()}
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
	next := *e.state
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

func (e *executor) publishDownload(ctx context.Context, entry Entry, p *Pending) error {
	hash, err := e.stageDownload(ctx, entry, p.TempPath)
	if err != nil {
		return err
	}
	next := *e.state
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

type countWriter struct {
	writer io.Writer
	count  int64
}

func (w *countWriter) Write(p []byte) (int, error) {
	n, err := w.writer.Write(p)
	w.count += int64(n)
	return n, err
}
