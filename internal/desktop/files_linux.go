package desktop

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/torfstack/grove/internal/daemon"
	"github.com/torfstack/grove/internal/privatefs"
	"github.com/torfstack/grove/internal/syncengine"
)

type FileBadge struct {
	Shortcut     string `json:"shortcut,omitempty"`
	Offline      bool   `json:"offline,omitempty"`
	SharedWrites bool   `json:"sharedWrites,omitempty"`
	Account      int    `json:"account"`
	Key          string `json:"key"`
	Status       string `json:"status"`
	Icon         string `json:"icon"`
	CanSync      bool   `json:"canSync"`
}

func (s *Setup) FileBadges(paths []string, number int) map[string]FileBadge {
	saved, err := s.savedRecord()
	if err != nil || !saved.Complete || saved.Disconnecting {
		return nil
	}
	root := saved.Request.Destination
	var selected []string
	for _, path := range paths {
		if rel, err := filepath.Rel(root, path); err == nil && filepath.IsLocal(rel) {
			selected = append(selected, path)
		}
	}
	if len(selected) == 0 {
		return nil
	}
	if !s.boundFolderPaths(saved) || !isFolder(root) {
		return nil
	}
	idx := syncengine.ReadFileIndex(saved.ProfileDir, saved.RegistryDir, syncengine.Binding{LocalDir: root, TokenFile: s.token(saved), RemoteRoot: saved.Request.RootID})
	if idx == nil {
		return nil
	}
	active, err := privatefs.ProbeLease(filepath.Join(saved.ProfileDir, "daemon.lock"))
	last, statusErr := daemon.LoadRecord(saved.ProfileDir)
	online := err == nil && active && statusErr == nil && last != nil && last.Phase != "paused" && last.Phase != "stopping" && last.Phase != "stopped" && last.Outcome != "failed" && last.RemoteOutcome != "failed"
	var finished time.Time
	if online && last.Phase == "waiting" && last.Outcome == "completed" && last.AttemptFinishedAt != nil {
		finished = *last.AttemptFinishedAt
	}
	key := connectionKey(saved)
	result := make(map[string]FileBadge)
	for _, path := range selected {
		status := idx.Status(path, online, finished)
		if status != "" {
			share := idx.Shared(path)
			if share.Key != "" {
				status = sharedBadge(share, online, !finished.IsZero())
			}
			result[path] = FileBadge{Shortcut: share.Key, Offline: share.Enabled, SharedWrites: share.TwoWay, Account: number, Key: key, Status: status, Icon: "grove-" + status, CanSync: online && status != "excluded"}
		}
	}
	return result
}

func (s *Setup) boundFolderPaths(saved record) bool {
	root := saved.Request.Destination
	var pin struct{ RegistryDir string }
	if privatefs.ReadJSON(filepath.Join(s.configRoot, "accounts.json"), &pin) != nil || pin.RegistryDir != saved.RegistryDir {
		return false
	}
	for _, dir := range []string{root, saved.RegistryDir, saved.ProfileDir} {
		if !filepath.IsAbs(dir) || filepath.Clean(dir) != dir || privatefs.NoSymlinks(dir) != nil {
			return false
		}
	}
	return true
}

func isFolder(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.IsDir()
}

func (s *Setup) RequestFileSync(ctx context.Context, key string) error {
	if key == "" {
		return errors.New("missing connection")
	}
	return s.Change(ctx, Change{Action: "sync", expectedConnection: key})
}

func sharedBadge(f syncengine.ShortcutChoice, online, finished bool) string {
	if f.ConflictKey != "" {
		return "conflict"
	}
	if !online || !f.Enabled {
		return "offline"
	}
	if f.Ready && finished {
		return "synced"
	}
	return "pending"
}
