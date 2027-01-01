package syncengine

import (
	"context"
	"errors"
	"io"
	"path/filepath"
	"slices"
	"strings"

	"github.com/torfstack/grove/internal/drive"
	"github.com/torfstack/grove/internal/privatefs"
)

const (
	sharedItemLimit   = 10_000
	sharedDepthLimit  = 100
	sharedFolderLimit = 5_000_000_000
	sharedFileLimit   = 500_000_000
)

var errSharedUnavailable = errors.New("cannot verify shared folder access or contents")
var errSharedLimit = errors.New("shared folder exceeds offline limits")

func checkSharedTarget(ctx context.Context, api drive.API, link Entry) error {
	current, err := api.Get(ctx, link.Remote.ID)
	if err != nil || !folderShortcut(current) || !current.OwnedByMe || current.DriveID != "" || current.Trashed || current.ExplicitlyTrashed || current.ID != link.Remote.ID || current.TargetID != link.Remote.TargetID || current.Name != link.Remote.Name || !slices.Equal(current.Parents, link.Remote.Parents) {
		return errSharedUnavailable
	}
	target, err := api.Get(ctx, current.TargetID)
	if err != nil || target.ID != current.TargetID || target.MIMEType != drive.FolderMIME || target.OwnedByMe || target.DriveID != "" || target.Trashed || target.ExplicitlyTrashed {
		return errors.New("choose a folder shared with you from another My Drive account")
	}
	return nil
}

type sharedScan struct {
	direct   *SharedFolder
	api      drive.API
	link     Entry
	snapshot Snapshot
	files    map[string]drive.File
	paths    map[string]drive.File
	bytes    int64
	rules    ignoreRules
}

func scanShared(ctx context.Context, api drive.API, link Entry, rules ignoreRules) (*sharedScan, error) {
	if err := checkSharedTarget(ctx, api, link); err != nil {
		return nil, err
	}
	scan := &sharedScan{api: api, link: link, paths: map[string]drive.File{}, files: map[string]drive.File{link.Remote.TargetID: {}, link.Remote.ID: {}}, rules: rules}
	return scan, scan.walk(ctx, link.Remote.TargetID, "", 0)
}

func (s *sharedScan) walk(ctx context.Context, parent, dir string, depth int) error {
	if depth > sharedDepthLimit {
		return errSharedLimit
	}
	files, err := drive.ListAll(ctx, s.api, drive.ChildrenQuery(parent))
	if err != nil {
		return err
	}
	slices.SortFunc(files, func(a, b drive.File) int { return strings.Compare(a.Name, b.Name) })
	for i, f := range files {
		if err := ctx.Err(); err != nil {
			return err
		}
		if _, seen := s.files[f.ID]; seen || !documentID.MatchString(f.ID) || !privatefs.SafeName(f.Name) || i > 0 && files[i-1].Name == f.Name || f.DriveID != "" || f.Trashed || f.ExplicitlyTrashed || len(f.Parents) != 1 || f.Parents[0] != parent {
			return errSharedUnavailable
		}
		s.files[f.ID] = f
		if len(s.paths) >= sharedItemLimit {
			return errSharedLimit
		}
		path := filepath.Join(dir, f.Name)
		if documentPath(path) || f.Name == sharedMarker || f.Name == documentMarker {
			return errSharedUnavailable
		}
		s.paths[path] = f
		if err := s.add(ctx, Entry{Path: path, Remote: f}, depth); err != nil {
			return err
		}
	}
	return nil
}

func (s *sharedScan) add(ctx context.Context, entry Entry, depth int) error {
	f := entry.Remote
	path := filepath.Join(s.link.Path, entry.Path)
	if s.rules.matches(path, f.MIMEType == drive.FolderMIME) {
		return nil
	}
	if f.MIMEType == drive.FolderMIME {
		s.snapshot.Entries = append(s.snapshot.Entries, entry)
		return s.walk(ctx, f.ID, entry.Path, depth+1)
	}
	reason := downloadIssue(f)
	if reason == "shortcut" {
		reason = "nested-shortcut"
	}
	if reason == "" && f.Size > sharedFileLimit {
		reason = "shared-limit"
	}
	if reason != "" {
		s.snapshot.skipped = append(s.snapshot.skipped, SkippedFile{Path: path, Reason: reason})
		return nil
	}
	s.bytes += f.Size
	if s.bytes > sharedFolderLimit {
		return errSharedLimit
	}
	s.snapshot.Entries = append(s.snapshot.Entries, entry)
	return nil
}

// Recheck the chain up to the pinned target before publishing a file.
func (s *sharedScan) Get(ctx context.Context, id string) (drive.File, error) {
	expected, ok := s.files[id]
	if !ok || len(expected.Parents) != 1 {
		return drive.File{}, errSharedUnavailable
	}
	if s.direct != nil && s.direct.single() {
		return s.direct.verifyTarget(ctx, s.api)
	}
	current, err := s.api.Get(ctx, id)
	if err != nil {
		return drive.File{}, err
	}
	for parent := expected.Parents[0]; parent != s.link.Remote.TargetID; {
		folder, err := s.api.Get(ctx, parent)
		old := s.files[parent]
		if err != nil || folder.ID != parent || folder.MIMEType != drive.FolderMIME || folder.DriveID != "" || folder.Trashed || folder.ExplicitlyTrashed || folder.Name != old.Name || len(old.Parents) != 1 || !slices.Equal(folder.Parents, old.Parents) {
			return drive.File{}, errSharedUnavailable
		}
		parent = old.Parents[0]
	}
	if current.ID != id || !slices.Equal(current.Parents, expected.Parents) || current.Name != expected.Name || current.DriveID != "" || current.Trashed || current.ExplicitlyTrashed {
		return drive.File{}, errSharedUnavailable
	}
	return current, s.verifyTarget(ctx)
}

func (s *sharedScan) Download(ctx context.Context, id string, out io.Writer) error {
	file, ok := s.files[id]
	if !ok || downloadIssue(file) != "" || file.Size > sharedFileLimit {
		return errSharedUnavailable
	}
	return s.api.Download(ctx, id, &boundedMedia{out, file.Size})
}

type boundedMedia struct {
	out       io.Writer
	remaining int64
}

func (w *boundedMedia) Write(p []byte) (int, error) {
	if int64(len(p)) > w.remaining {
		return 0, errDownloadMismatch
	}
	n, err := w.out.Write(p)
	w.remaining -= int64(n)
	return n, err
}

func (*sharedScan) List(context.Context, string, string) (drive.Page, error) {
	return drive.Page{}, errSharedUnavailable
}
func (*sharedScan) Trash(context.Context, string) error { return errSharedUnavailable }
func (*sharedScan) Create(context.Context, drive.Create, io.Reader) (drive.File, error) {
	return drive.File{}, errSharedUnavailable
}
