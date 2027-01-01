package syncengine

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"

	"github.com/torfstack/grove/internal/drive"
)

var errSharedSave = errors.New("cannot save shared folder download state")

func (r *syncRun) syncShared(ctx context.Context) error {
	for i, f := range r.ex.state.Shared {
		if !f.Enabled {
			continue
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		var link Entry
		for _, item := range r.snapshot.shortcuts {
			if f.matches(item) {
				link = item
				break
			}
		}
		if link.Path == "" && (r.ignoredShare(f.Path) || r.outsideSelection(f.Path)) {
			continue
		}
		reason := "shared-unavailable"
		if link.Path != "" {
			warnings, err := r.downloadShared(drive.WithTargetKey(ctx, link.Remote), i, link)
			if err == nil {
				r.snapshot.skipped = append(r.snapshot.skipped, warnings...)
				continue
			}
			if errors.Is(err, errSharedSave) {
				return err
			}
			if errors.Is(err, errSharedLimit) {
				reason = "shared-limit"
			}
		}
		r.snapshot.skipped = append(r.snapshot.skipped, SkippedFile{Path: f.Path, Reason: reason})
	}
	return ctx.Err()
}

func (r *syncRun) ignoredShare(path string) bool {
	for ; path != "."; path = filepath.Dir(path) {
		if r.rules.matches(path, true) {
			return true
		}
	}
	return false
}

func (r *syncRun) outsideSelection(path string) bool {
	state := r.ex.state
	return state.partial() && !selectedLocalScope(r.snapshot, state.Selection.FolderIDs)(path)
}

func (r *syncRun) downloadShared(ctx context.Context, index int, link Entry) ([]SkippedFile, error) {
	scan, err := scanShared(ctx, r.ex.api, link, r.rules)
	if err != nil {
		return nil, err
	}
	f := r.ex.state.Shared[index]
	root, err := r.ex.openShared(index)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	state := f.downloads()
	child := executor{api: scan, root: root, state: &state, downloadSession: downloadSession{shared: true}}
	child.save = func() error {
		next := r.ex.state.Shared[index]
		next.Completed, next.Pending, next.Transaction = state.Completed, state.Pending, state.Transaction
		return r.ex.saveShared(index, next)
	}
	if err = child.recover(ctx, scan.snapshot); err != nil {
		return nil, err
	}
	local, err := scanLocalScope(ctx, root, map[string]bool{sharedMarker: true}, nil)
	if err != nil {
		return nil, err
	}
	plan, changed := sharedPlan(scan.snapshot.Entries, local, state.Completed)
	if !fitsSharedLimit(state.Completed, plan) {
		return nil, errSharedLimit
	}
	warnings := scan.snapshot.skipped
	if changed {
		warnings = append(warnings, SkippedFile{Path: f.Path, Reason: "shared-changes"})
	}
	completed := trackTransfers(plan, nil, r.opts.progress, r.opts.beginTransfers)
	for _, op := range plan.Operations {
		if err = child.execute(ctx, op); err != nil {
			return nil, err
		}
		if completed != nil {
			completed(op)
		}
		r.result.recordOperation(op)
	}
	return warnings, nil
}

func (e *executor) saveShared(index int, f SharedFolder) error {
	next := *e.state
	next.Shared = slices.Clone(next.Shared)
	next.Shared[index] = f
	if err := e.persist(next); err != nil {
		return errors.Join(errSharedSave, err)
	}
	return nil
}

func (e *executor) openShared(index int) (*os.Root, error) {
	f := e.state.Shared[index]
	if err := rootPath(e.root, f.Path); err != nil {
		return nil, err
	}
	created := false
	if f.Root == nil {
		err := e.root.Mkdir(f.Path, 0700)
		created = err == nil
		if err != nil && !errors.Is(err, os.ErrExist) {
			return nil, errSharedOverlap
		}
		if err := e.parentSync(f.Path); err != nil {
			return nil, err
		}
	}
	root, err := e.root.OpenRoot(f.Path)
	if err != nil {
		return nil, errSharedUnavailable
	}
	if err = e.verifySharedRoot(root, index, f, created); err != nil {
		_ = root.Close()
		return nil, err
	}
	return root, nil
}

func (e *executor) verifySharedRoot(root *os.Root, index int, f SharedFolder, created bool) error {
	info, err := root.Stat(".")
	if err != nil {
		return errSharedUnavailable
	}
	identity, err := fileIdentity(info)
	if err != nil {
		return err
	}
	if created {
		marker, err := root.OpenFile(sharedMarker, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return errSharedOverlap
		}
		_, writeErr := marker.WriteString(f.Marker)
		if err = errors.Join(writeErr, marker.Sync(), marker.Close(), e.parentSync(filepath.Join(f.Path, sharedMarker))); err != nil {
			return errSharedUnavailable
		}
	} else {
		marker, err := root.Lstat(sharedMarker)
		if err != nil || !marker.Mode().IsRegular() || marker.Size() != int64(len(f.Marker)) {
			return errSharedUnavailable
		}
		content, err := root.ReadFile(sharedMarker)
		if err != nil || string(content) != f.Marker {
			return errSharedUnavailable
		}
	}
	if f.Root != nil {
		if identity != *f.Root {
			return errSharedUnavailable
		}
		return nil
	}
	f.Root = &identity
	return e.saveShared(index, f)
}

// Keep missing or edited copies and block descendants of a colliding directory.
func sharedPlan(entries []Entry, local []LocalEntry, previous []Completed) (Plan, bool) {
	byPath := map[string]Completed{}
	byID := map[string]Completed{}
	for _, c := range previous {
		byPath[c.Path] = c
		byID[c.RemoteID] = c
	}
	disk := map[string]LocalEntry{}
	for _, item := range local {
		disk[item.Path] = item
	}
	parents := map[string]bool{".": true}
	var plan Plan
	changed := false
	for _, entry := range entries {
		before, known := byID[entry.Remote.ID]
		item, exists := disk[entry.Path]
		if !parents[filepath.Dir(entry.Path)] || known && (!sameLocation(entry, before) || !matchesLocal(before, item)) || !known && (exists || byPath[entry.Path].RemoteID != "") {
			changed = true
			continue
		}
		if entryKind(entry) == "folder" {
			parents[entry.Path] = true
		}
		if known {
			delete(byID, entry.Remote.ID)
		}
		if op := sharedOperation(entry, before); op.Kind != OpSkip {
			plan.Operations = append(plan.Operations, op)
		}
	}
	return plan, changed || len(byID) > 0
}

// Include retained downloads so deleting and adding remote files cannot
// silently grow the local collection past its limit.
func fitsSharedLimit(previous []Completed, plan Plan) bool {
	var size int64
	for _, c := range previous {
		size += c.Size
	}
	for _, op := range plan.Operations {
		switch op.Kind {
		case OpReplace:
			size -= op.Before[0].Size
		case OpDownload:
		default:
			continue
		}
		size += op.Entry.Remote.Size
		if size > sharedFolderLimit {
			return false
		}
	}
	return true
}

func sameLocation(entry Entry, c Completed) bool {
	return c.Path == entry.Path && entryKind(entry) == c.Kind
}

func sharedOperation(entry Entry, before Completed) Operation {
	op := Operation{Kind: OpDownload, Entry: entry}
	if before.RemoteID == "" {
		if entryKind(entry) == "folder" {
			op.Kind = OpMkdir
		}
		return op
	}
	op.Before = []Completed{before}
	switch {
	case same(entry, before):
		op.Kind = OpSkip
	case entry.Remote.MD5 == before.MD5 && entry.Remote.Size == before.Size:
		op.Kind = OpRecord
	default:
		op.Kind = OpReplace
	}
	return op
}
