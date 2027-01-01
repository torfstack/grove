package syncengine

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/torfstack/grove/internal/drive"
	"github.com/torfstack/grove/internal/privatefs"
)

const sharedQuery = "sharedWithMe and trashed = false"
const sharedDirectory = "Shared with me"

type SharedItem struct {
	Key, Name, Owner, Reason       string
	Folder, Editable, Downloadable bool
	Choice                         *ShortcutChoice
}

type SharedPreview struct {
	Destination    string
	Count, Skipped int
	Bytes          int64
	Folder         bool
}

type sharedListing struct {
	api     drive.API
	state   State
	trail   []string
	current drive.File
}

func (s Service) openListing(ctx context.Context, opts Options, state State, trail []string) (listing sharedListing, closeAPI func() error, err error) {
	open := s.OpenAPI
	if open == nil {
		open = s.defaultOpenAPI
	}
	api, closeAPI, err := open(ctx, opts.TokenFile, "read-only")
	if err != nil {
		return listing, nil, err
	}
	listing = sharedListing{api: api, state: state}
	if err = listing.follow(ctx, trail); err != nil {
		return listing, nil, errors.Join(err, closeAPI())
	}
	return listing, closeAPI, nil
}

func (s Service) browseListing(ctx context.Context, profile string, binding Binding, trail []string) (sharedListing, func() error, error) {
	deadline := time.Now().Add(2 * time.Second)
	for {
		listing, closeAPI, err := s.tryListing(ctx, profile, binding, trail)
		if !errors.Is(err, privatefs.ErrLocked) {
			return listing, closeAPI, err
		}
		if time.Now().After(deadline) {
			return sharedListing{}, nil, errors.New("account is busy syncing, try again shortly")
		}
		select {
		case <-ctx.Done():
			return sharedListing{}, nil, ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
}

func (s Service) tryListing(ctx context.Context, profile string, binding Binding, trail []string) (sharedListing, func() error, error) {
	opts, state, lock, err := existingProfile(ctx, profile)
	if err != nil {
		return sharedListing{}, nil, err
	}
	if err = lock.Close(); err != nil {
		return sharedListing{}, nil, err
	}
	if binding != state.Binding {
		return sharedListing{}, nil, errSharedUnavailable
	}
	return s.openListing(ctx, opts, state, trail)
}

func sharedKey(f drive.File) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(f.ID+"\x00"+f.Name+"\x00"+f.MIMEType)))
}

func driveURL(id string) string { return "https://drive.google.com/open?id=" + id }

func (l *sharedListing) follow(ctx context.Context, keys []string) error {
	if len(keys) > sharedDepthLimit+1 {
		return errSharedLimit
	}
	for _, key := range keys {
		if !validHash(key, 32) {
			return errSharedUnavailable
		}
		items, err := l.children(ctx)
		if err != nil {
			return err
		}
		index := slices.IndexFunc(items, func(f drive.File) bool { return sharedKey(f) == key })
		if index < 0 {
			return errors.New("shared item changed, refresh the list")
		}
		l.current = items[index]
		l.trail = append(l.trail, l.current.ID)
	}
	return nil
}

func sharedContext(ctx context.Context, f drive.File) context.Context {
	if !documentID.MatchString(f.ResourceKey) {
		return ctx
	}
	return drive.WithTargetKey(ctx, drive.File{TargetID: f.ID, TargetKey: f.ResourceKey})
}

func (l sharedListing) children(ctx context.Context) ([]drive.File, error) {
	query := sharedQuery
	if l.current.ID != "" {
		if l.current.MIMEType != drive.FolderMIME {
			return nil, errSharedUnavailable
		}
		query = drive.ChildrenQuery(l.current.ID)
	}
	files, err := drive.ListAll(sharedContext(ctx, l.current), l.api, query)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var result []drive.File
	for _, f := range files {
		if f.DriveID != "" || f.Trashed || f.ExplicitlyTrashed {
			continue
		}
		if !documentID.MatchString(f.ID) || seen[f.ID] || slices.Contains(l.trail, f.ID) {
			return nil, errSharedUnavailable
		}
		if l.current.ID != "" && (len(f.Parents) != 1 || f.Parents[0] != l.current.ID) {
			return nil, errSharedUnavailable
		}
		seen[f.ID] = true
		result = append(result, f)
	}
	return result, nil
}

func (s Service) BrowseShared(ctx context.Context, profile string, binding Binding, trail []string) (items []SharedItem, err error) {
	l, closeAPI, err := s.browseListing(ctx, profile, binding, trail)
	if err != nil {
		return nil, err
	}
	defer closeResult(closeAPI, &err)
	files, err := l.children(ctx)
	if err != nil {
		return nil, err
	}
	choices := l.state.shortcutChoices()
	for _, f := range files {
		item := SharedItem{Key: sharedKey(f), Name: f.Name, Owner: f.Owner, Folder: f.MIMEType == drive.FolderMIME, Editable: f.CanEdit, Downloadable: f.CanDownload}
		for i, saved := range l.state.Shared {
			if saved.TargetID == f.ID && saved.AliasOf == "" {
				item.Choice = &choices[i]
				break
			}
		}
		item.Reason = l.reason(f)
		items = append(items, item)
	}
	slices.SortStableFunc(items, func(a, b SharedItem) int {
		if a.Folder != b.Folder {
			if a.Folder {
				return -1
			}
			return 1
		}
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	return items, nil
}

func (l sharedListing) reason(f drive.File) string {
	switch {
	case f.OwnedByMe:
		return "Owned by you"
	case !privatefs.SafeName(f.Name) || documentPath(f.Name) || f.Name == sharedMarker || f.Name == documentMarker:
		return "Unsupported local name"
	case f.MIMEType != drive.FolderMIME && downloadIssue(f) != "":
		return "Online only"
	case f.MIMEType != drive.FolderMIME && f.Size > sharedFileLimit:
		return "Over 500 MB"
	}
	for _, p := range l.state.Shared {
		if p.TargetID == f.ID || (p.Enabled || len(p.Completed) > 0) && slices.Contains(l.trail, p.TargetID) || slices.Contains(p.Direct, f.ID) {
			return "Already linked in Grove"
		}
		if p.direct() && p.Path == f.Name {
			return "Local name already in use"
		}
		for _, c := range p.Completed {
			if c.RemoteID == f.ID {
				return "Already in a shared folder"
			}
		}
	}
	return ""
}

func (s Service) SharedURL(ctx context.Context, profile string, binding Binding, trail []string) (url string, err error) {
	l, closeAPI, err := s.browseListing(ctx, profile, binding, trail)
	if err != nil {
		return "", err
	}
	defer closeResult(closeAPI, &err)
	if l.current.ID == "" {
		return "", errSharedUnavailable
	}
	return driveURL(l.current.ID), nil
}

func (l sharedListing) preview(ctx context.Context) (SharedFolder, SharedPreview, error) {
	f := l.current
	if f.ID == "" {
		return SharedFolder{}, SharedPreview{}, errSharedUnavailable
	}
	if reason := l.reason(f); reason != "" {
		return SharedFolder{}, SharedPreview{}, errors.New(reason)
	}
	selected := SharedFolder{Path: f.Name, Direct: l.trail, DirectType: f.MIMEType, TargetID: f.ID, ShortcutID: "direct_" + sharedKey(f), StageID: nonce(), Enabled: true}
	scan, err := scanDirect(sharedContext(ctx, f), l.api, selected, l.state.rules())
	if err != nil {
		return SharedFolder{}, SharedPreview{}, err
	}
	if err = scan.checkOverlap(l.state.Shared, selected); err != nil {
		return SharedFolder{}, SharedPreview{}, err
	}
	preview := SharedPreview{Destination: filepath.Join(sharedDir(l.state.Binding), f.Name), Skipped: len(scan.snapshot.skipped), Folder: !selected.single()}
	for _, e := range scan.snapshot.Entries {
		if entryKind(e) == "file" {
			preview.Count++
			preview.Bytes += e.Remote.Size
		}
	}
	return selected, preview, nil
}

func (s Service) PreviewShared(ctx context.Context, profile string, binding Binding, trail []string) (preview SharedPreview, err error) {
	l, closeAPI, err := s.browseListing(ctx, profile, binding, trail)
	if err != nil {
		return preview, err
	}
	defer closeResult(closeAPI, &err)
	_, preview, err = l.preview(ctx)
	return preview, err
}
