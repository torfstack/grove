package syncengine

import (
	"errors"
	"io/fs"
	"os"
)

// Persist the staging directory identity before creating the marker. Only
// a fully marked directory can appear at the user-visible shortcut path.
func (e *executor) openShared(index int) (*os.Root, error) {
	f := e.state.Shared[index]
	if err := rootPath(e.root, f.Path); err != nil {
		return nil, err
	}
	if f.Root == nil {
		if err := e.publishSharedRoot(index, f); err != nil {
			return nil, err
		}
		f = e.state.Shared[index]
	}
	root, err := openIdentifiedRoot(e.root, f.localRoot(), *f.Root)
	if err != nil {
		return nil, err
	}
	if !markedSharedRoot(root) {
		_ = root.Close()
		return nil, errSharedUnavailable
	}
	return root, nil
}

func (e *executor) publishSharedRoot(index int, f SharedFolder) error {
	stage := f.stagePath()
	if err := rootPath(e.root, stage); err != nil {
		return err
	}
	if f.Stage == nil {
		if _, err := e.root.Lstat(f.Path); !errors.Is(err, os.ErrNotExist) {
			return errSharedOverlap
		}
		identity, err := e.prepareSharedStage(stage)
		if err != nil {
			return err
		}
		f.Stage = &identity
		if err = e.saveShared(index, f); err != nil {
			return err
		}
	}
	if _, err := e.root.Lstat(stage); err == nil {
		if err = markSharedRoot(e.root, stage, *f.Stage); err != nil {
			return err
		}
		if err = moveNoReplace(e.root, stage, f.Path); err != nil {
			return err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return errSharedUnavailable
	}
	root, err := openIdentifiedRoot(e.root, f.Path, *f.Stage)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	if !markedSharedRoot(root) {
		return errSharedUnavailable
	}
	if err = e.parentSync(f.Path); err != nil {
		return err
	}
	f.Root, f.Stage = f.Stage, nil
	return e.saveShared(index, f)
}

func (e *executor) prepareSharedStage(path string) (FileIdentity, error) {
	if err := e.root.Mkdir(path, 0700); err != nil && !errors.Is(err, os.ErrExist) {
		return FileIdentity{}, errSharedOverlap
	}
	info, err := e.root.Lstat(path)
	if err != nil || !info.IsDir() {
		return FileIdentity{}, errSharedOverlap
	}
	entries, err := fs.ReadDir(e.root.FS(), path)
	if err != nil || len(entries) != 0 {
		return FileIdentity{}, errSharedOverlap
	}
	if err = e.parentSync(path); err != nil {
		return FileIdentity{}, err
	}
	return fileIdentity(info)
}

func openIdentifiedRoot(parent *os.Root, path string, expected FileIdentity) (*os.Root, error) {
	root, err := parent.OpenRoot(path)
	if err != nil {
		return nil, errSharedUnavailable
	}
	info, err := root.Stat(".")
	if err == nil {
		actual, err := fileIdentity(info)
		if err == nil && actual == expected {
			return root, nil
		}
	}
	_ = root.Close()
	return nil, errSharedUnavailable
}

func markedSharedRoot(root *os.Root) bool {
	info, err := root.Lstat(sharedMarker)
	return err == nil && info.Mode().IsRegular() && info.Size() == 0
}

func markSharedRoot(parent *os.Root, path string, identity FileIdentity) error {
	root, err := openIdentifiedRoot(parent, path, identity)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	entries, err := fs.ReadDir(root.FS(), ".")
	if err != nil || len(entries) > 1 || len(entries) == 1 && !markedSharedRoot(root) {
		return errSharedOverlap
	}
	if len(entries) == 0 {
		marker, err := root.OpenFile(sharedMarker, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return errSharedOverlap
		}
		if err = errors.Join(marker.Sync(), marker.Close()); err != nil {
			return errSharedUnavailable
		}
	}
	dir, err := root.Open(".")
	if err != nil {
		return errSharedUnavailable
	}
	return errors.Join(dir.Sync(), dir.Close())
}
