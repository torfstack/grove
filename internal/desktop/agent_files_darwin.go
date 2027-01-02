package desktop

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/torfstack/grove/contrib/macos/launchagents"
	"github.com/torfstack/grove/internal/auth"
	"github.com/torfstack/grove/internal/daemon"
	"github.com/torfstack/grove/internal/privatefs"
	"github.com/torfstack/grove/internal/syncengine"
)

type launchManager struct {
	instance, root, binary, config, plist, login string
	content                                      []byte
}

func NewMacAccount(executable string, number int, authentication auth.Service, engine syncengine.Service) (*Setup, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	instance := "desktop"
	if number == 2 {
		instance = "desktop2"
	} else if number != 1 {
		return nil, errors.New("choose account 1 or 2")
	}
	macOS := filepath.Dir(executable)
	if !filepath.IsAbs(executable) || filepath.Base(macOS) != "MacOS" || filepath.Base(filepath.Dir(macOS)) != "Contents" {
		return nil, errors.New("launch Grove from the app bundle")
	}
	return newMacAccount(home, filepath.Join(filepath.Dir(macOS), "Helpers", "groved"), instance, authentication, engine)
}

func newMacAccount(home, binary, instance string, authentication auth.Service, engine syncengine.Service) (*Setup, error) {
	library := filepath.Join(home, "Library")
	root := filepath.Join(library, "Application Support", "Grove")
	label := "com.torfstack.groved." + instance
	m := &launchManager{instance: instance, root: root, binary: binary,
		config: filepath.Join(root, "daemons", instance+".json"),
		plist:  filepath.Join(root, "LaunchAgents", label+".plist"),
		login:  filepath.Join(library, "LaunchAgents", label+".plist")}
	if err := m.checkPaths(); err != nil {
		return nil, err
	}
	escape := func(value string) string {
		var b bytes.Buffer
		_ = xml.EscapeText(&b, []byte(value))
		return b.String()
	}
	m.content = []byte(strings.NewReplacer("@GROVE_LABEL@", label, "@GROVED_PATH@", escape(binary), "@GROVE_CONFIG@", escape(m.config)).Replace(launchagents.Daemon))
	setup, err := New(filepath.Join(root, instance), filepath.Join(root, "State"), authentication, engine, m)
	if err != nil {
		return nil, err
	}
	setup.instance, setup.configRoot = instance, root
	return setup, nil
}

func (m *launchManager) checkPaths() error {
	for _, path := range []string{m.binary, m.config, m.plist, m.login, filepath.Join(m.root, m.instance), filepath.Join(m.root, "State")} {
		if !filepath.IsAbs(path) || strings.ContainsAny(path, "\r\n") || privatefs.NoSymlinks(path) != nil {
			return errors.New("invalid macOS desktop path")
		}
	}
	info, err := os.Stat(m.binary)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 {
		return errors.New("install Grove with the bundled groved helper")
	}
	return nil
}

func (m *launchManager) ValidateDestination(path string) error {
	for _, other := range []string{m.root, filepath.Dir(m.login), filepath.Dir(filepath.Dir(filepath.Dir(m.binary)))} {
		if overlaps(strings.ToLower(path), strings.ToLower(other)) {
			return errors.New("destination overlaps Grove service files")
		}
	}
	return nil
}

func (m *launchManager) agentFile(path string) (bool, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm() != 0600 || info.Sys().(*syscall.Stat_t).Uid != uint32(os.Geteuid()) || info.Size() != int64(len(m.content)) {
		return false, errors.New("unverified desktop agent file")
	}
	data, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(data, m.content) {
		return false, errors.New("desktop agent has changed")
	}
	return true, nil
}

func (m *launchManager) checkFiles(profile, registry string, mode daemon.Mode, partial bool) error {
	if err := m.checkPaths(); err != nil {
		return err
	}
	runtime, err := m.agentFile(m.plist)
	if err != nil {
		return err
	}
	login, err := m.agentFile(m.login)
	if err != nil {
		return err
	}
	if !runtime && (!partial || login) {
		return errors.New("missing runtime agent")
	}
	if _, err := os.Lstat(m.config); partial && !runtime && errors.Is(err, os.ErrNotExist) {
		return nil
	}
	cfg, err := daemon.LoadConfig(m.config)
	if err != nil || !cfg.Desktop || cfg.ProfileDir != profile || cfg.RegistryDir != registry || cfg.Mode != mode {
		return errors.New("desktop daemon configuration does not match")
	}
	return nil
}

func (m *launchManager) install(profile, registry string, mode daemon.Mode, atLogin bool) error {
	login, err := m.agentFile(m.login)
	if err != nil {
		return err
	}
	if login && !atLogin {
		return errors.New("unexpected login agent")
	}
	if _, err := os.Lstat(m.config); errors.Is(err, os.ErrNotExist) {
		data, err := desktopConfig(profile, registry, mode)
		if err != nil {
			return err
		}
		if err := installFile(m.config, data); err != nil {
			return err
		}
	}
	if err := installFile(m.plist, m.content); err != nil {
		return err
	}
	if err := m.checkFiles(profile, registry, mode, false); err != nil {
		return err
	}
	if atLogin {
		return installFile(m.login, m.content)
	}
	return nil
}

func (m *launchManager) setLogin(ctx context.Context, old, next bool) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := m.checkPaths(); err != nil {
		return err
	}
	current, err := m.agentFile(m.login)
	if err != nil || current != old {
		return errors.New("desktop login preference changed")
	}
	if current == next {
		return nil
	}
	if next {
		err = installFile(m.login, m.content)
	} else {
		err = m.removeLogin()
	}
	if err != nil {
		return err
	}
	if enabled, err := m.agentFile(m.login); err != nil || enabled != next {
		return errors.New("cannot verify Grove login preference")
	}
	return nil
}

func (m *launchManager) removeLogin() error {
	if err := privatefs.OutsideGit(m.login); err != nil {
		return err
	}
	if enabled, err := m.agentFile(m.login); err != nil || !enabled {
		return errors.New("desktop login preference changed")
	}
	if err := os.Remove(m.login); err != nil {
		return errors.New("cannot remove Grove login item")
	}
	dir, err := os.Open(filepath.Dir(m.login))
	if err != nil {
		return errors.New("cannot verify login item directory")
	}
	if err := errors.Join(dir.Sync(), dir.Close()); err != nil {
		return errors.New("cannot save login preference")
	}
	return nil
}
