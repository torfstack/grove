package syncengine

import (
	"context"
	"errors"
	"io"
	"path/filepath"
	"slices"

	"github.com/torfstack/grove/internal/drive"
)

var errSharedReadOnly = errors.New("shared change requires edit access")

func verifySharedEdit(expected, current drive.File) error {
	if !expected.CanModifyContent || !current.CanModifyContent {
		return errSharedReadOnly
	}
	return validateMedia(expected, current, true)
}

// Shared uploads use the ordinary durable journal with an additional
// boundary for the pinned target and each file's current capabilities.
type sharedWriter struct {
	*sharedScan
	writes     drive.SyncMutationAPI
	owner      *executor
	folder     SharedFolder
	createPath string
}

func (e *executor) checkSharedParent(ctx context.Context, entry Entry) error {
	w, ok := e.mutation.(*sharedWriter)
	if !ok || len(entry.Remote.Parents) != 1 || !safeRelative(entry.Path) || filepath.Base(entry.Path) != entry.Remote.Name {
		return errSharedUnavailable
	}
	parent := entry.Remote.Parents[0]
	if filepath.Dir(entry.Path) == "." {
		if parent != w.link.Remote.TargetID {
			return errSharedUnavailable
		}
	} else if p := w.paths[filepath.Dir(entry.Path)]; p.ID != parent || p.MIMEType != drive.FolderMIME {
		return errSharedUnavailable
	}
	if err := w.checkScope(ctx); err != nil {
		return err
	}
	if current, exists := w.paths[entry.Path]; exists {
		if current.ID != entry.Remote.ID || len(current.Parents) != 1 || current.Parents[0] != parent {
			return errSharedOverlap
		}
		return nil
	}
	if entry.Remote.HeadRevisionID != "" {
		return errSharedUnavailable
	}
	w.createPath = entry.Path
	return w.allowCreate(ctx, parent, entry.Remote.Name)
}

func (w *sharedWriter) checkScope(ctx context.Context) error {
	if w.folder.Root == nil || rootPath(w.owner.root, w.folder.localRoot()) != nil {
		return errSharedUnavailable
	}
	root, err := openIdentifiedRoot(w.owner.root, w.folder.localRoot(), *w.folder.Root)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	if !markedSharedRoot(root) {
		return errSharedUnavailable
	}
	if w.folder.direct() {
		return w.verifyTarget(ctx)
	}
	if err := w.owner.verifyAncestorChain(ctx, w.link); err != nil {
		return err
	}
	return checkSharedTarget(ctx, w.api, w.link)
}

func (w *sharedWriter) allowCreate(ctx context.Context, parent, name string) error {
	var folder drive.File
	var err error
	if parent == w.link.Remote.TargetID {
		if err = w.verifyTarget(ctx); err != nil {
			return err
		}
		folder, err = w.api.Get(ctx, parent)
	} else {
		folder, err = w.Get(ctx, parent)
	}
	if err != nil || folder.ID != parent || folder.MIMEType != drive.FolderMIME || folder.Trashed || folder.ExplicitlyTrashed || folder.DriveID != "" || !folder.CanAddChildren {
		return errSharedReadOnly
	}
	siblings, err := drive.ListAll(ctx, w.api, drive.ChildrenQuery(parent))
	if err != nil {
		return err
	}
	if slices.ContainsFunc(siblings, func(f drive.File) bool { return f.Name == name }) {
		return errSharedOverlap
	}
	return nil
}

func (w *sharedWriter) GenerateIDs(ctx context.Context, count int) ([]string, error) {
	return w.writes.GenerateIDs(ctx, count)
}

func (w *sharedWriter) CreateWithID(ctx context.Context, id string, input drive.Create, content io.Reader, size int64) (drive.File, error) {
	if _, exists := w.files[id]; exists || !documentID.MatchString(id) || size > sharedFileLimit {
		return drive.File{}, errSharedOverlap
	}
	if w.createPath == "" || filepath.Base(w.createPath) != input.Name {
		return drive.File{}, errSharedUnavailable
	}
	f, err := w.writes.CreateWithID(ctx, id, input, content, size)
	if err != nil {
		return drive.File{}, err
	}
	if f.ID != id || !f.OwnedByMe || f.Name != input.Name || f.Trashed || f.ExplicitlyTrashed || f.DriveID != "" || len(f.Parents) != 1 || f.Parents[0] != input.ParentID || f.Properties["grove_operation"] != input.Properties["grove_operation"] || input.Properties["grove_operation"] == "" {
		return drive.File{}, errSharedUnavailable
	}
	w.files[id] = f
	w.paths[w.createPath] = f
	w.createPath = ""
	return f, nil
}

func (w *sharedWriter) UpdateContent(ctx context.Context, id string, input drive.Update, content io.Reader, size int64) (drive.File, error) {
	previous, ok := w.files[id]
	if !ok || !previous.CanModifyContent || !input.ContentChanged || input.AddParent != "" || input.RemoveParent != "" || input.Name != "" || size > sharedFileLimit {
		return drive.File{}, errSharedReadOnly
	}
	f, err := w.writes.UpdateContent(ctx, id, input, content, size)
	if err != nil {
		return drive.File{}, err
	}
	if w.folder.single() {
		f.Parents = []string{id}
	}
	if f.ID != id || f.OwnedByMe != previous.OwnedByMe || !slices.Equal(f.Parents, previous.Parents) || f.Trashed || f.ExplicitlyTrashed || f.DriveID != "" || !f.CanDownload {
		return drive.File{}, errSharedUnavailable
	}
	w.files[id] = f
	return f, nil
}

func (w *sharedWriter) ListRevisions(ctx context.Context, id string) ([]drive.Revision, error) {
	if _, err := w.Get(ctx, id); err != nil {
		return nil, err
	}
	return w.writes.ListRevisions(ctx, id)
}
func (w *sharedWriter) SetRevisionKeepForever(ctx context.Context, id, rev string, keep bool) error {
	if err := w.checkScope(ctx); err != nil {
		return err
	}
	fresh, err := w.Get(ctx, id)
	if err != nil || !fresh.CanModifyContent {
		return errSharedReadOnly
	}
	return w.writes.SetRevisionKeepForever(ctx, id, rev, keep)
}
func (w *sharedWriter) DownloadRevision(ctx context.Context, id, rev string, dst io.Writer) error {
	fresh, err := w.Get(ctx, id)
	if err != nil || !fresh.CanDownload {
		return errSharedReadOnly
	}
	return w.writes.DownloadRevision(ctx, id, rev, &boundedMedia{dst, sharedFileLimit})
}

func (s *sharedScan) canUploadEdit(entry Entry, before Completed, item LocalEntry) bool {
	f := entry.Remote
	return item.Kind == "file" && item.Size <= sharedFileLimit && f.CanModifyContent && same(entry, before) && f.HeadRevisionID != "" && f.ModifiedTime != "" && f.HeadRevisionID == before.HeadRevisionID && f.ModifiedTime == before.ModifiedTime
}

func (s *sharedScan) addLocal(plan *Plan, local []LocalEntry, tracked map[string]Completed, parents map[string]bool) bool {
	blocked := false
	for _, item := range local {
		path := item.Path
		if _, known := tracked[path]; known {
			continue
		}
		if _, exists := s.paths[path]; exists {
			continue
		}
		dir := filepath.Dir(path)
		if !parents[dir] || item.Size > sharedFileLimit || s.rules.matches(filepath.Join(s.link.Path, path), item.Kind == "folder") {
			blocked = true
			continue
		}
		if parent, known := s.paths[dir]; known && !parent.CanAddChildren {
			blocked = true
			continue
		}
		plan.Operations = append(plan.Operations, Operation{Kind: OpCreate, Local: item})
		if item.Kind == "folder" {
			parents[path] = true
		}
	}
	return blocked
}
