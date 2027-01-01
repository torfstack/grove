package syncengine

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"strings"

	"github.com/torfstack/grove/internal/drive"
)

var errSharedSave = errors.New("cannot save shared folder download state")

func (r *syncRun) syncShared(ctx context.Context) error {
	for i, f := range r.ex.state.Shared {
		if err := ctx.Err(); err != nil {
			return err
		}
		warnings, err := r.syncSharedFolder(ctx, i, f)
		if errors.Is(err, errSharedSave) {
			return err
		}
		for j := range warnings {
			warnings[j].Direct = f.direct()
		}
		r.snapshot.skipped = append(r.snapshot.skipped, warnings...)
	}
	return ctx.Err()
}

func (r *syncRun) syncSharedFolder(ctx context.Context, index int, f SharedFolder) ([]SkippedFile, error) {
	if f.direct() {
		warnings, err := r.syncDirect(ctx, index, f)
		return sharedResult(f, warnings, err)
	}
	if !f.Enabled {
		if !r.ex.state.DesktopLinks || f.Missing {
			return nil, nil
		}
		if err := r.ex.publishShortcut(index); err != nil {
			return []SkippedFile{{Path: f.displayPath(), Reason: "shared-unavailable"}}, err
		}
		return nil, nil
	}
	if err := r.ex.recoverShared(ctx, index); err != nil {
		return []SkippedFile{{Path: f.displayPath(), Reason: "shared-recovery"}}, err
	}
	if r.ignoredShare(f.Path) || r.outsideSelection(f.Path) {
		return nil, nil
	}
	for _, link := range r.snapshot.shortcuts {
		if !f.matches(link) {
			continue
		}
		warnings, err := r.downloadShared(drive.WithTargetKey(ctx, link.Remote), index, link)
		return sharedResult(f, warnings, err)
	}
	return []SkippedFile{{Path: f.displayPath(), Reason: "shared-unavailable"}}, nil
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
	return r.applyShared(ctx, index, scan)
}

func (r *syncRun) applyShared(ctx context.Context, index int, scan *sharedScan) ([]SkippedFile, error) {
	f := r.ex.state.Shared[index]
	if err := scan.checkOverlap(r.ex.state.Shared, f); err != nil {
		return nil, err
	}
	root, err := r.ex.openShared(index)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	child := r.ex.sharedExecutor(index, root)
	child.api = scan
	write := f.TwoWay && r.opts.sharedAccess && !r.ex.state.Selection.NeedsDownload()
	if write {
		api, ok := r.ex.api.(drive.SyncMutationAPI)
		if !ok {
			return nil, errSharedReadOnly
		}
		child.mutation = &sharedWriter{sharedScan: scan, writes: api, owner: r.ex, folder: f}
		child.remoteRoot = f.TargetID
		child.resumeUploads = true
	}
	if f.uploadPending() {
		if !write {
			return nil, errSharedReadOnly
		}
		if err = child.replay().recoverUpload(ctx); err != nil {
			return nil, err
		}
	}
	if len(child.state.Conflicts) > 0 {
		return []SkippedFile{{Path: f.displayPath(), Reason: "shared-conflict"}}, nil
	}
	return r.transferShared(ctx, index, child, scan, write)
}

func (r *syncRun) transferShared(ctx context.Context, index int, child *executor, scan *sharedScan, write bool) ([]SkippedFile, error) {
	f := r.ex.state.Shared[index]
	root, state := child.root, child.state
	local, err := scanLocalScope(ctx, root, map[string]bool{sharedMarker: true}, f.include())
	if err != nil {
		return nil, err
	}
	plan, changed := scan.sharedPlan(local, state.Completed, write)
	if !scan.fitsSharedLimit(state.Completed, plan) {
		return nil, errSharedLimit
	}
	warnings := scan.snapshot.skipped
	if changed {
		warnings = append(warnings, SkippedFile{Path: f.displayPath(), Reason: "shared-changes"})
	}
	completed := trackTransfers(plan, nil, r.opts.progress, r.opts.beginTransfers)
	for _, op := range plan.Operations {
		if err = child.execute(ctx, op); err != nil {
			return nil, err
		}
		if len(state.Conflicts) > 0 {
			return []SkippedFile{{Path: f.displayPath(), Reason: "shared-conflict"}}, nil
		}
		if completed != nil {
			completed(op)
		}
		r.result.recordOperation(op)
	}
	if !f.Ready {
		next := r.ex.state.Shared[index]
		next.Ready = true
		if err := r.ex.saveShared(index, next); err != nil {
			return nil, err
		}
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

// Keep missing or edited copies and block descendants of a colliding directory.
func (s *sharedScan) sharedPlan(local []LocalEntry, previous []Completed, write bool) (Plan, bool) {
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
	for _, entry := range s.snapshot.Entries {
		before, known := byID[entry.Remote.ID]
		item, exists := disk[entry.Path]
		if !parents[filepath.Dir(entry.Path)] || known && !sameLocation(entry, before) || !known && (exists || byPath[entry.Path].RemoteID != "") {
			changed = true
			continue
		}
		if known && !matchesLocal(before, item) {
			if write && s.canUploadEdit(entry, before, item) {
				plan.Operations = append(plan.Operations, Operation{Kind: OpUpload, Entry: entry, Local: item, Before: []Completed{before}})
				delete(byID, entry.Remote.ID)
			}
			continue
		}
		if entryKind(entry) == "folder" {
			parents[entry.Path] = true
		}
		delete(byID, entry.Remote.ID)
		if op := sharedOperation(entry, before); op.Kind != OpSkip {
			plan.Operations = append(plan.Operations, op)
		}
	}
	if write && (s.direct == nil || !s.direct.single()) && s.addLocal(&plan, local, byPath, parents) {
		changed = true
	}
	return plan, changed || len(byID) > 0
}

// Include retained downloads so deleting and adding remote files cannot
// silently grow the local collection past its limit.
func (s *sharedScan) fitsSharedLimit(previous []Completed, plan Plan) bool {
	items := len(s.paths)
	var size int64
	for _, c := range previous {
		size += c.Size
	}
	for _, op := range plan.Operations {
		switch op.Kind {
		case OpReplace, OpUpload:
			size -= op.Before[0].Size
		case OpCreate:
			items++
			depth := strings.Count(op.Local.Path, string(filepath.Separator))
			if op.Local.Kind == "folder" {
				depth++
			}
			if items > sharedItemLimit || depth > sharedDepthLimit {
				return false
			}
		case OpDownload:
		default:
			continue
		}
		if op.Kind == OpCreate || op.Kind == OpUpload {
			size += op.Local.Size
		} else {
			size += op.Entry.Remote.Size
		}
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

func sharedResult(f SharedFolder, warnings []SkippedFile, err error) ([]SkippedFile, error) {
	if err == nil || errors.Is(err, errSharedSave) {
		return warnings, err
	}
	reason := "shared-unavailable"
	if errors.Is(err, errSharedLimit) {
		reason = "shared-limit"
	} else if errors.Is(err, errSharedReadOnly) {
		reason = "shared-permission"
	}
	return []SkippedFile{{Path: f.displayPath(), Reason: reason}}, nil
}
