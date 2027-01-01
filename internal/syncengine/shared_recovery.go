package syncengine

import (
	"context"
	"os"
)

func (e *executor) sharedExecutor(index int, root *os.Root) *executor {
	state := e.state.Shared[index].downloads()
	child := &executor{profileDir: e.profileDir, root: root, state: &state, downloadSession: downloadSession{shared: true}}
	child.save = func() error {
		next := e.state.Shared[index]
		next.Conflicts = state.Conflicts
		next.Completed, next.Pending, next.Transaction = state.Completed, state.Pending, state.Transaction
		return e.saveShared(index, next)
	}
	return child
}

// Settle published copies and discard unpublished stages before asking
// Drive for access again. A revoked share must not strand a local backup.
func (e *executor) recoverShared(ctx context.Context, index int) error {
	f := e.state.Shared[index]
	if f.uploadPending() || f.Pending == nil && f.Transaction == nil {
		return nil
	}
	root, err := e.openShared(index)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	child := e.sharedExecutor(index, root)
	if f.Pending != nil {
		return child.downloads().recoverLocalDownload(ctx, f.Pending)
	}
	return child.recoverSharedReplacement(ctx, *f.Transaction)
}

func (e *executor) recoverSharedReplacement(ctx context.Context, j Journal) error {
	if j.Phase == "intent" || j.Phase == "cancelled" {
		return e.cancelReplacement(ctx, j)
	}
	target := j.Operation.Entry.Path
	old := j.Operation.Before[0]
	backup, err := e.inspectFile(ctx, j.BackupPath, old)
	if err != nil {
		return err
	}
	present, check := e.inspectFile(ctx, target, j.After[0])
	if present && check == nil {
		return e.finishReplacement(ctx, j, backup)
	}
	if j.Phase == "committed" {
		return errSharedUnavailable
	}
	if backup {
		if present {
			return errSharedOverlap
		}
		if err = moveNoReplace(e.root, j.BackupPath, target); err != nil {
			return err
		}
		if err = e.parentSync(target); err != nil {
			return err
		}
	}
	return e.cancelReplacement(ctx, j)
}
