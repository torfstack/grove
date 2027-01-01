package syncengine

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"
)

func scanLocal(ctx context.Context, root *os.Root, ignored map[string]bool) ([]LocalEntry, error) {
	return scanLocalScope(ctx, root, ignored, nil)
}

func scanLocalScope(ctx context.Context, root *os.Root, ignored map[string]bool, includes func(string) bool) ([]LocalEntry, error) {
	return scanLocalFiltered(ctx, root, ignored, includes, nil, nil)
}
func scanLocalFiltered(ctx context.Context, root *os.Root, ignored map[string]bool, includes func(string) bool, rules ignoreRules, hidden map[string]bool) ([]LocalEntry, error) {
	return walkLocal(ctx, root, ignored, includes, rules, hidden, true)
}

func walkLocal(ctx context.Context, root *os.Root, ignored map[string]bool, includes func(string) bool, rules ignoreRules, hidden map[string]bool, destinationRoot bool) ([]LocalEntry, error) {
	var entries []LocalEntry
	err := fs.WalkDir(root.FS(), ".", func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return errors.New("cannot scan local destination")
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if path == "." {
			return nil
		}
		if destinationRoot && documentPath(path) {
			return skipDocuments(root, path, d)
		}
		if err := checkReservedMarker(d.Name(), ignored[path]); err != nil {
			return err
		}
		if includes != nil && !includes(path) {
			return skipLocal(d)
		}
		if folder, ok := hidden[path]; ok && folder != d.IsDir() {
			return errors.New("file and folder collide at an ignored path")
		}
		if rules.matches(path, d.IsDir()) {
			return skipLocal(d)
		}
		if err := rootPath(root, path); err != nil {
			return err
		}
		if ignored[path] {
			return skipLocal(d)
		}
		entry, err := readLocalEntry(root, path, d)
		if err != nil {
			return err
		}
		entries = append(entries, entry)
		return nil
	})
	return entries, err
}

func skipDocuments(root *os.Root, path string, d fs.DirEntry) error {
	if path != documentDir || !d.IsDir() {
		return errDocumentCollision
	}
	if err := checkCollection(root); err != nil {
		return err
	}
	return fs.SkipDir

}

func skipLocal(d fs.DirEntry) error {
	if d.IsDir() {
		return fs.SkipDir
	}
	return nil

}

func readLocalEntry(root *os.Root, path string, d fs.DirEntry) (LocalEntry, error) {
	if d.Type()&os.ModeSymlink != 0 {
		return LocalEntry{}, errors.New("local symlinks are unsupported")
	}
	if d.IsDir() {
		return LocalEntry{Path: path, Kind: "folder"}, nil
	}
	info, err := d.Info()
	if err != nil || !info.Mode().IsRegular() {
		return LocalEntry{}, errors.New("unsupported local file type")
	}
	f, err := root.Open(path)
	if err != nil {
		return LocalEntry{}, errors.New("cannot open local file")
	}
	hash := sha256.New()
	_, readErr := io.Copy(hash, f)
	closeErr := f.Close()
	if readErr != nil || closeErr != nil {
		return LocalEntry{}, errors.New("cannot hash local file")
	}
	return LocalEntry{Path: path, Kind: "file", Size: info.Size(), SHA256: hex.EncodeToString(hash.Sum(nil))}, nil

}

func checkReservedMarker(name string, ignored bool) error {
	if name == sharedMarker && !ignored {
		return errors.New("shared folder moved outside its reserved path")
	}
	if name == documentMarker {
		return errDocumentCollision
	}
	return nil
}
