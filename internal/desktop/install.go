package desktop

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/torfstack/grove/internal/daemon"
	"github.com/torfstack/grove/internal/privatefs"
)

func desktopConfig(profile, registry string, mode daemon.Mode) ([]byte, error) {
	data, err := json.MarshalIndent(struct {
		Desktop  bool        `json:"desktop"`
		Version  int         `json:"version"`
		Profile  string      `json:"profile_dir"`
		Registry string      `json:"registry_dir"`
		Mode     daemon.Mode `json:"mode"`
	}{Desktop: true, Version: 1, Profile: profile, Registry: registry, Mode: mode}, "", "  ")
	if err != nil {
		return nil, errors.New("cannot encode desktop daemon configuration")
	}
	return append(data, '\n'), nil
}

func installFile(path string, content []byte) error {
	if err := privatefs.OutsideGit(path); err != nil {
		return err
	}
	if info, err := os.Lstat(path); err == nil {
		if info.Mode().IsRegular() {
			if data, err := os.ReadFile(path); err == nil && bytes.Equal(data, content) {
				return nil
			}
		}
		return errors.New("another service is using the desktop instance")
	} else if !errors.Is(err, os.ErrNotExist) {
		return errors.New("cannot inspect desktop service file")
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return errors.New("cannot create service file directory")
	}
	file, err := os.CreateTemp(dir, ".grove-desktop-*")
	if err != nil {
		return errors.New("cannot stage desktop service file")
	}
	defer func() { _ = os.Remove(file.Name()) }()
	_, writeErr := file.Write(content)
	if err := errors.Join(writeErr, file.Sync(), file.Close()); err != nil {
		return errors.New("cannot save desktop service file")
	}
	if err := os.Link(file.Name(), path); err != nil {
		return errors.New("cannot install desktop service file")
	}
	parent, err := os.Open(dir)
	if err != nil {
		return errors.New("cannot open service file directory")
	}
	if err := errors.Join(parent.Sync(), parent.Close()); err != nil {
		return errors.New("cannot sync service file directory")
	}
	return nil
}
