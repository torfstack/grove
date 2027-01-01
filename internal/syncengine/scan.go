package syncengine

import (
	"context"
	"errors"
	"github.com/torfstack/grove/internal/drive"
	"github.com/torfstack/grove/internal/privatefs"
	"path/filepath"
	"sort"
)

func Scan(ctx context.Context, api drive.API, rootID string) (Snapshot, error) {
	return scanRemote(ctx, api, rootID, nil, scanPolicy{})
}

func scanSelectedFolders(ctx context.Context, api drive.API, rootID string, ids []string) (Snapshot, error) {
	return scanFolders(ctx, api, rootID, ids, scanPolicy{})
}

type ignoreMatch func(string, bool) bool

type scanPolicy struct {
	discover        bool
	shared          []SharedFolder
	ignore          ignoreMatch
	skipUnsupported bool
}

func scanFolders(ctx context.Context, api drive.API, rootID string, ids []string, policy scanPolicy) (Snapshot, error) {
	scope := make(map[string]SelectionFolder)
	if len(ids) == 0 {
		return scanRemote(ctx, api, rootID, scope, policy)
	}
	folders, err := discoverSelectionFolders(ctx, api, rootID)
	if err != nil {
		return Snapshot{}, err
	}
	byID := make(map[string]string, len(folders))
	byPath := make(map[string]string, len(folders))
	for _, folder := range folders {
		byID[folder.ID] = folder.Path
		byPath[folder.Path] = folder.ID
	}
	for _, id := range ids {
		path, ok := byID[id]
		if !ok {
			return Snapshot{}, errors.New("selected folder is missing or outside the bound root")
		}
		scope[path] = SelectionFolder{ID: id, Path: path}
	}
	for _, id := range ids {
		for path := filepath.Dir(byID[id]); path != "."; path = filepath.Dir(path) {
			if _, ok := scope[path]; !ok {
				scope[path] = SelectionFolder{ID: byPath[path]}
			}
		}
	}
	return scanRemote(ctx, api, rootID, scope, policy)
}

func scanRemote(ctx context.Context, api drive.API, rootID string, scope map[string]SelectionFolder, policy scanPolicy) (Snapshot, error) {
	root, err := api.Get(ctx, rootID)
	if err != nil {
		return Snapshot{}, err
	}
	if root.ID != rootID || root.MIMEType != drive.FolderMIME || !root.OwnedByMe || root.DriveID != "" || root.Trashed || root.ExplicitlyTrashed {
		return Snapshot{}, errors.New("remote root must be an owned My Drive folder")
	}
	scan := remoteScan{api: api, scope: scope, scanPolicy: policy, seen: map[string]bool{rootID: true}, verified: make(map[string]bool)}
	if err := scan.walk(ctx, rootID, "", scope == nil); err != nil {
		return Snapshot{}, err
	}
	if len(scan.verified) != len(scope) {
		return Snapshot{}, errors.New("selected folder ancestry changed during scan")
	}
	return scan.out, nil
}

type remoteScan struct {
	api   drive.API
	scope map[string]SelectionFolder
	scanPolicy
	seen, verified map[string]bool
	out            Snapshot
}

func (s *remoteScan) walk(ctx context.Context, id, path string, full bool) error {
	files, err := drive.ListAll(ctx, s.api, drive.ChildrenQuery(id))
	if err != nil {
		return err
	}
	counts := make(map[string]int)
	for _, file := range files {
		counts[file.Name]++
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Name < files[j].Name })
	for _, f := range files {
		if err := ctx.Err(); err != nil {
			return err
		}
		child := filepath.Join(path, f.Name)
		target, needed := s.scope[child]
		if !full && !needed {
			continue
		}
		if s.ignored(child, f) {
			if needed {
				return errors.New("ignore rule would hide a selected folder or its parent")
			}
			if f.MIMEType == drive.FolderMIME {
				s.hideFolder(child)
			}
			continue
		}
		if err := s.addEntry(id, child, f, counts[f.Name]); err != nil {
			return err
		}
		if f.MIMEType == drive.FolderMIME {
			if err := s.walk(ctx, f.ID, child, full || target.Path != ""); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *remoteScan) ignored(child string, f drive.File) bool {
	return s.ignore != nil && privatefs.SafeName(f.Name) && s.ignore(child, f.MIMEType == drive.FolderMIME || folderShortcut(f))
}

func (s *remoteScan) hideFolder(child string) {
	if s.out.ignorePathKinds == nil {
		s.out.ignorePathKinds = map[string]bool{}
	}
	s.out.ignorePathKinds[child] = true

}

func (s *remoteScan) addEntry(id, child string, f drive.File, count int) error {
	target, needed := s.scope[child]
	if needed {
		if target.ID != f.ID || f.MIMEType != drive.FolderMIME || count != 1 {
			return errors.New("selected folder ancestry changed during scan")
		}
		s.verified[child] = true
	}
	if !privatefs.SafeName(f.Name) || count != 1 || s.seen[f.ID] || f.ID == "" {
		return errors.New("unsafe or duplicate remote name or identity")
	}
	s.seen[f.ID] = true
	if !f.OwnedByMe || f.DriveID != "" || f.Trashed || f.ExplicitlyTrashed || len(f.Parents) != 1 || f.Parents[0] != id {
		return errors.New("unsupported remote ownership or parent")
	}
	if documentPath(child) || f.Name == documentMarker || f.Name == sharedMarker {
		return errDocumentCollision
	}
	if folderShortcut(f) {
		link := Entry{Path: child, Remote: f}
		s.out.shortcuts = append(s.out.shortcuts, link)
		if s.discover {
			return nil
		}
		for _, share := range s.shared {
			if share.matches(link) {
				return nil
			}
		}
	}
	if _, ok := editors[f.MIMEType]; ok {
		if !documentID.MatchString(f.ID) || !documentVersion.MatchString(f.Version) || f.MD5 != "" {
			return errors.New("invalid Google document metadata")
		}
		s.out.documents = append(s.out.documents, Entry{Path: child, Remote: f})
		return nil
	}
	if f.MIMEType != drive.FolderMIME {
		if reason := downloadIssue(f); reason != "" {
			return s.skipFile(child, f.ID, reason)
		}
	}
	entry := Entry{Path: child, Remote: f}
	s.out.Entries = append(s.out.Entries, entry)
	return nil

}
