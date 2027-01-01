package syncengine

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/torfstack/grove/internal/drive"
)

// ShortcutChoice keeps Drive IDs and resource keys out of the webview.
type ShortcutChoice struct {
	Single                    bool
	Key, Path, Primary        string
	ConflictKey, ConflictPath string
	Retained                  bool
	TwoWay, Ready             bool
	Enabled, Unavailable      bool
}

func (f SharedFolder) key() string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(f.Path+"\x00"+f.ShortcutID+"\x00"+f.TargetID)))
}

func newSharedFolder(link Entry) SharedFolder {
	return SharedFolder{Path: link.Path, ShortcutID: link.Remote.ID, TargetID: link.Remote.TargetID}
}

func (s Service) Shortcuts(ctx context.Context, profile string, expected Binding) (choices []ShortcutChoice, err error) {
	opts, state, lock, err := existingProfile(ctx, profile)
	if err != nil {
		return nil, err
	}
	defer closeResult(lock.Close, &err)
	if state.Binding != expected {
		return nil, errors.New("profile binding changed")
	}
	links, err := s.shortcutLinks(ctx, opts, state, "", false)
	if err != nil && (len(state.Shared) == 0 || ctx.Err() != nil) {
		return nil, err
	}
	if state.DesktopLinks && err != nil {
		choices = state.shortcutChoices()
		for i := range choices {
			choices[i].Unavailable = true
		}
		return choices, nil
	}
	if state.DesktopLinks {
		if _, err := state.discoverShortcuts(links); err != nil {
			return nil, err
		}
		return state.shortcutChoices(), nil
	}
	seen := map[string]bool{}
	for _, link := range links {
		f := newSharedFolder(link)
		choice := ShortcutChoice{Key: f.key(), Path: f.Path}
		for _, saved := range state.Shared {
			if saved.matches(link) {
				choice.Enabled = saved.Enabled
			} else if saved.Path == f.Path || saved.TargetID == f.TargetID || saved.ShortcutID == f.ShortcutID {
				choice.Unavailable = true
			}
		}
		seen[choice.Key] = true
		choices = append(choices, choice)
	}
	for _, f := range state.Shared {
		if !seen[f.key()] {
			choices = append(choices, ShortcutChoice{Key: f.key(), Path: f.Path, Enabled: f.Enabled, Unavailable: true})
		}
	}
	return choices, nil
}

func (s Service) shortcutLinks(ctx context.Context, opts Options, state State, enable string, write bool) (links []Entry, err error) {
	open := s.OpenAPI
	if open == nil {
		open = s.defaultOpenAPI
	}
	access := "read-only"
	if write {
		access = "read-write"
	}
	api, closeAPI, err := open(ctx, opts.TokenFile, access)
	if err != nil {
		return nil, err
	}
	defer closeResult(closeAPI, &err)
	for _, f := range state.Shared {
		if f.direct() && f.key() == enable {
			return nil, f.checkPermission(ctx, api, write)
		}
	}
	snapshot, err := state.scanForRun(ctx, api, opts.RemoteRoot, true)
	if err != nil {
		return nil, err
	}
	if enable == "" {
		return snapshot.shortcuts, nil
	}
	for _, link := range snapshot.shortcuts {
		if newSharedFolder(link).key() != enable {
			continue
		}
		if err = state.checkShortcut(ctx, api, link, write); err != nil {
			return nil, err
		}
		return []Entry{link}, nil
	}
	return nil, errors.New("shortcut changed, review folders again")
}

func (s State) canChangeShares() bool {
	return s.PopulationComplete && s.Pending == nil && s.Transaction == nil && s.ProbePath == "" && len(s.Conflicts) == 0 && !s.Selection.NeedsDownload()
}

// SetShortcut runs under the desktop settings guard and the profile lock.
func (s Service) SetShortcut(ctx context.Context, profile string, expected Binding, key string, enable bool) (err error) {
	opts, state, lock, err := existingProfile(ctx, profile)
	if err != nil {
		return err
	}
	defer closeResult(lock.Close, &err)
	if state.Binding != expected || !state.canChangeShares() {
		return errors.New("verify profile and finish sync before changing shared folders")
	}
	if enable {
		if err = s.approveShare(ctx, opts, &state, key); err != nil {
			return err
		}
	}
	for i, f := range state.Shared {
		if f.AliasOf != "" || f.key() != key {
			continue
		}
		if enable && f.Enabled {
			return nil
		}
		if !enable && (f.Transaction != nil || f.Pending != nil) {
			return errors.New("finish shared folder recovery first")
		}
		state.Shared[i].Enabled = enable
		if !enable {
			state.Shared[i].TwoWay = false
			state.Shared[i].Ready = false
		}
		if err = state.validateShared(); err != nil {
			return err
		}
		if err = ctx.Err(); err != nil {
			return err
		}
		return saveState(opts.ProfileDir, state)
	}
	return errors.New("review the current shortcut first")
}

func (s *State) reserveShared(f SharedFolder) error {
	for _, saved := range s.Shared {
		if saved.key() == f.key() {
			return nil
		}
	}
	root, err := os.OpenRoot(s.Binding.LocalDir)
	if err != nil {
		return errors.New("cannot open sync folder")
	}
	defer func() { _ = root.Close() }()
	if err = rootPath(root, f.Path); err != nil {
		return err
	}
	if _, err = root.Lstat(f.Path); !errors.Is(err, os.ErrNotExist) {
		return errors.New("an item already exists at the shortcut location")
	}
	if parent, err := root.Lstat(filepath.Dir(f.Path)); err != nil || !parent.IsDir() {
		return errors.New("download the containing folder first")
	}
	f.StageID = nonce()
	s.Shared = append(s.Shared, f)
	return nil
}

func (s Service) approveShare(ctx context.Context, opts Options, state *State, key string) error {
	links, err := s.shortcutLinks(ctx, opts, *state, key, false)
	if err != nil || len(links) == 0 {
		return err
	}
	return state.reserveShared(newSharedFolder(links[0]))
}

func (s State) checkShortcut(ctx context.Context, api drive.API, link Entry, write bool) error {
	ctx = drive.WithTargetKey(ctx, link.Remote)
	if err := checkSharedTarget(ctx, api, link); err != nil {
		return err
	}
	if write {
		target, err := api.Get(ctx, link.Remote.TargetID)
		if err != nil || target.ID != link.Remote.TargetID || !target.CanAddChildren {
			return errors.New("your permissions do not allow you to add files to this shared folder")
		}
	}
	if s.SharedRoot == nil {
		return nil
	}
	scan, err := scanShared(ctx, api, link, s.rules())
	if err != nil {
		return err
	}
	return scan.checkOverlap(s.Shared, newSharedFolder(link))
}
