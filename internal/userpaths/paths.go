package userpaths

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
)

func ConfigHome() (string, error) {
	if runtime.GOOS != "linux" {
		return os.UserConfigDir()
	}
	return xdgHome("XDG_CONFIG_HOME", ".config")
}

func StateHome() (string, error) {
	if runtime.GOOS != "linux" {
		base := os.Getenv("XDG_STATE_HOME")
		if base != "" && !filepath.IsAbs(base) {
			return "", errors.New("XDG_STATE_HOME must be absolute")
		}
	}
	return xdgHome("XDG_STATE_HOME", filepath.Join(".local", "state"))
}

func xdgHome(key, fallback string) (string, error) {
	if path := os.Getenv(key); filepath.IsAbs(path) {
		return filepath.Clean(path), nil
	}
	home, err := os.UserHomeDir()
	if err != nil || !filepath.IsAbs(home) {
		return "", errors.New("cannot determine absolute home directory")
	}
	return filepath.Join(home, fallback), nil
}
