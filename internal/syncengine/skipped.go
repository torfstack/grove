package syncengine

import (
	"errors"
	"strings"

	"github.com/torfstack/grove/internal/drive"
)

// SkippedFile is a desktop warning. Only the current scan can establish
// identity, so the profile stores no Drive IDs for these entries.
type SkippedFile struct {
	Direct bool   `json:"direct,omitempty"`
	Path   string `json:"path"`
	Reason string `json:"reason"`
}

func (f SkippedFile) valid() bool {
	switch f.Reason {
	case "shared-conflict", "shared-permission", "shared-recovery", "nested-shortcut", "shared-unavailable", "shared-changes", "shared-limit", "shortcut", "form", "drawing", "google-file", "permission", "size", "checksum", "version", "type":
		return safeRelative(f.Path) && (!f.Direct || strings.HasPrefix(f.Path, sharedDirectory+"/"))
	}
	return false
}

func validateSkippedFiles(files []SkippedFile) error {
	type location struct {
		path   string
		direct bool
	}
	warnings := make(map[location]bool, len(files))
	for _, skipped := range files {
		key := location{skipped.Path, skipped.Direct}
		if !skipped.valid() || warnings[key] {
			return errors.New("invalid skipped file warning")
		}
		warnings[key] = true
	}
	return nil
}

func downloadIssue(f drive.File) string {
	switch f.MIMEType {
	case "":
		return "type"
	case "application/vnd.google-apps.shortcut":
		return "shortcut"
	case "application/vnd.google-apps.form":
		return "form"
	case "application/vnd.google-apps.drawing":
		return "drawing"
	}
	switch {
	case strings.HasPrefix(f.MIMEType, "application/vnd.google-apps."):
		return "google-file"
	case !f.CanDownload:
		return "permission"
	case !f.HasSize || f.Size < 0:
		return "size"
	case f.Version == "":
		return "version"
	}
	if !validHash(f.MD5, 16) {
		return "checksum"
	}
	return ""
}

func (s *remoteScan) skipFile(child, id, reason string) error {
	if !s.skipUnsupported {
		return errors.New("unsupported remote file or missing metadata")
	}
	if s.out.skippedIDs == nil {
		s.out.skippedIDs = make(map[string]string)
	}
	s.out.skippedIDs[id] = child
	s.out.skipped = append(s.out.skipped, SkippedFile{Path: child, Reason: reason})
	return nil
}

func (s Snapshot) checkSkipped(baseline []Completed) error {
	if len(s.skipped) == 0 {
		return nil
	}
	paths := make(map[string]string, len(s.skipped))
	for id, path := range s.skippedIDs {
		paths[path] = id
	}
	for _, c := range baseline {
		path, byID := s.skippedIDs[c.RemoteID]
		id, byPath := paths[c.Path]
		if (byID || byPath) && (path != c.Path || id != c.RemoteID || c.Kind != "file") {
			return errors.New("skipped Drive item overlaps a moved or replaced file")
		}
	}
	return nil
}
