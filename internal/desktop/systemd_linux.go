package desktop

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/godbus/dbus/v5"
	"golang.org/x/sys/unix"

	"github.com/torfstack/grove/contrib/systemd"
	"github.com/torfstack/grove/internal/auth"
	"github.com/torfstack/grove/internal/daemon"
	"github.com/torfstack/grove/internal/privatefs"
	"github.com/torfstack/grove/internal/syncengine"
)

func NewAccount(configHome, stateHome, binary string, number int, authentication auth.Service, engine syncengine.Service) (*Setup, error) {
	instance := "desktop"
	switch number {
	case 1:
	case 2:
		instance = "desktop2"
	default:
		return nil, errors.New("choose account 1 or 2")
	}
	manager, err := newSystemd(configHome, binary, instance)
	if err != nil {
		return nil, err
	}
	root, err := privatefs.Canonical(filepath.Join(configHome, "grove"))
	if err != nil {
		return nil, err
	}

	s, err := New(filepath.Join(root, instance), filepath.Join(stateHome, "grove"), authentication, engine, manager)
	if err != nil {
		return nil, err
	}
	if s.dir != filepath.Join(root, instance) {
		return nil, errors.New("account configuration cannot be a symlink")
	}
	s.instance, s.configRoot = instance, root
	return s, nil
}

func (s *Setup) ConfigDir() string { return s.dir }

func (s *Setup) Instance() string { return s.instance }

type Systemd struct {
	unitPath   string
	configPath string
	binary     string
	command    func(context.Context, string, ...string) ([]byte, error)
	verify     func(int, string, string, string) bool
	unitPaths  func(context.Context) ([]string, error)
}

func NewSystemd(configDir, binary string) (*Systemd, error) {
	return newSystemd(configDir, binary, "desktop")
}

func newSystemd(configDir, binary, instance string) (*Systemd, error) {
	if !filepath.IsAbs(configDir) || !filepath.IsAbs(binary) || filepath.Base(binary) != "groved" {
		return nil, errors.New("absolute config directory and groved executable are required")
	}
	return &Systemd{
		unitPath:   filepath.Join(configDir, "systemd", "user", "groved@"+instance+".service"),
		configPath: filepath.Join(configDir, "grove", "daemons", instance+".json"),
		binary:     binary,
		command:    managerCommand,
		verify:     ownsRunningProfile,
		unitPaths:  userUnitPaths,
	}, nil
}

func (s *Systemd) ValidateDestination(destination string) error {
	for _, path := range []string{s.configPath, s.unitPath} {
		dir, err := privatefs.Canonical(filepath.Dir(path))
		if err != nil {
			return err
		}
		if overlaps(destination, dir) {
			return errors.New("destination overlaps desktop service files")
		}
	}
	return nil
}

func userUnitPaths(ctx context.Context) ([]string, error) {
	conn, err := dbus.ConnectSessionBus(dbus.WithContext(ctx))
	if err != nil {
		return nil, errors.New("cannot connect to the systemd user session")
	}
	defer func() { _ = conn.Close() }()
	manager := conn.Object("org.freedesktop.systemd1", "/org/freedesktop/systemd1")
	var value dbus.Variant
	if err := manager.CallWithContext(ctx, "org.freedesktop.DBus.Properties.Get", 0, "org.freedesktop.systemd1.Manager", "UnitPath").Store(&value); err != nil {
		return nil, errors.New("cannot read the systemd user unit search path")
	}
	paths, ok := value.Value().([]string)
	if !ok {
		return nil, errors.New("invalid systemd user unit search path")
	}
	return paths, nil
}

func (s *Systemd) checkUnitPath(ctx context.Context) error {
	dir, err := privatefs.Canonical(filepath.Dir(s.unitPath))
	if err != nil {
		return err
	}
	paths, err := s.unitPaths(ctx)
	if err != nil {
		return err
	}
	for _, path := range paths {
		resolved, err := privatefs.Canonical(path)
		if err == nil && resolved == dir {
			return nil
		}
	}
	return fmt.Errorf("the systemd user manager does not load units from %q; align XDG_CONFIG_HOME with the graphical session", dir)
}

func (s *Systemd) Preflight(ctx context.Context, profile, registry string, mode daemon.Mode) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if info, err := os.Stat(s.binary); err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 {
		return errors.New("install the grove desktop app alongside groved")
	}
	if err := s.checkUnitPath(ctx); err != nil {
		return err
	}
	unit, err := s.properties(ctx)
	if err != nil {
		return err
	}
	if !s.canInstall(unit) {
		return errors.New("another systemd unit is using the desktop instance")
	}
	if unit["ActiveState"] == "active" {
		if !s.matches(unit) || !s.matchesFiles(profile, registry, mode) || !s.owns(unit, profile) {
			return errors.New("cannot verify the running Grove user service")
		}
	}
	for _, path := range []string{s.configPath, s.unitPath} {
		info, err := os.Lstat(path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil || !info.Mode().IsRegular() {
			return errors.New("cannot inspect desktop service files")
		}
		if path == s.unitPath {
			if data, err := os.ReadFile(path); err != nil || !bytes.Equal(data, s.unitContent()) {
				return errors.New("another systemd unit is using the desktop instance")
			}
			continue
		}
		cfg, err := daemon.LoadConfig(path)
		if err != nil || cfg.ProfileDir != profile || cfg.RegistryDir != registry || cfg.Mode != mode {
			return errors.New("another daemon configuration is using the desktop instance")
		}
	}
	return nil
}

func (s *Systemd) Ensure(ctx context.Context, profile, registry string, mode daemon.Mode, atLogin bool) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if err := s.Preflight(ctx, profile, registry, mode); err != nil {
		return err
	}
	if err := s.ensureConfig(profile, registry, mode); err != nil {
		return err
	}
	content := s.unitContent()
	if err := installFile(s.unitPath, content); err != nil {
		return err
	}
	if _, err := s.command(ctx, "daemon-reload"); err != nil {
		return err
	}
	unit, err := s.properties(ctx)
	if err != nil {
		return err
	}
	if !s.matches(unit) {
		return errors.New("systemd did not load the expected Grove user service")
	}
	if _, err := s.command(ctx, "start", filepath.Base(s.unitPath)); err != nil {
		return err
	}
	if err := s.waitForOwnership(ctx, profile); err != nil {
		return err
	}
	want := "disabled"
	if atLogin {
		want = "enabled"
	}
	if unit["UnitFileState"] != want {
		action := "disable"
		if atLogin {
			action = "enable"
		}
		if _, err := s.command(ctx, action, filepath.Base(s.unitPath)); err != nil {
			return err
		}
	}
	unit, err = s.properties(ctx)
	if err != nil || unit["UnitFileState"] != want {
		return errors.New("could not verify start-at-login setting")
	}
	if !s.matches(unit) || unit["ActiveState"] != "active" {
		return errors.New("the Grove user service did not stay active")
	}
	if !s.matchesFiles(profile, registry, mode) || !s.owns(unit, profile) {
		return errors.New("cannot verify the running Grove user service")
	}
	return nil
}

func (s *Systemd) canInstall(unit map[string]string) bool {
	if unit["LoadState"] == "not-found" {
		return true
	}
	if unit["Id"] != filepath.Base(s.unitPath) || unit["DropInPaths"] != "" || unit["LoadState"] != "loaded" {
		return false
	}
	path := unit["FragmentPath"]
	if path == s.unitPath {
		return true
	}
	if unit["ActiveState"] != "inactive" || unit["UnitFileState"] != "disabled" || filepath.Base(path) != "groved@.service" {
		return false
	}
	data, err := os.ReadFile(path)
	return err == nil && bytes.Equal(data, []byte(systemd.Template))
}

func (s *Systemd) matches(unit map[string]string) bool {
	return unit["Id"] == filepath.Base(s.unitPath) && unit["FragmentPath"] == s.unitPath &&
		unit["LoadState"] == "loaded" && unit["DropInPaths"] == "" && unit["NeedDaemonReload"] == "no"
}

func (s *Systemd) matchesFiles(profile, registry string, mode daemon.Mode) bool {
	info, err := os.Lstat(s.unitPath)
	if err != nil || !info.Mode().IsRegular() {
		return false
	}
	unit, err := os.ReadFile(s.unitPath)
	if err != nil || !bytes.Equal(unit, s.unitContent()) {
		return false
	}
	cfg, err := daemon.LoadConfig(s.configPath)
	return err == nil && cfg.ProfileDir == profile && cfg.RegistryDir == registry && cfg.Mode == mode
}

func (s *Systemd) owns(unit map[string]string, profile string) bool {
	pid, err := strconv.Atoi(unit["MainPID"])
	return err == nil && pid > 0 && s.verify(pid, s.binary, s.configPath, profile)
}

func ownsRunningProfile(pid int, binary, config, profile string) bool {
	base := filepath.Join("/proc", strconv.Itoa(pid))
	running, err := os.Stat(filepath.Join(base, "exe"))
	if err != nil {
		return false
	}
	want, err := os.Stat(binary)
	if err != nil || !os.SameFile(running, want) {
		return false
	}
	args, err := os.ReadFile(filepath.Join(base, "cmdline"))
	if err != nil || string(args) != binary+"\x00--config\x00"+config+"\x00" {
		return false
	}
	return ownsLease(pid, filepath.Join(profile, "daemon.lock"))
}

func ownsLease(pid int, path string) bool {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return false
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return false
	}
	table, err := os.Open("/proc/locks")
	if err != nil {
		return false
	}
	defer func() { _ = table.Close() }()
	return hasExclusiveFlock(bufio.NewScanner(table), pid, uint64(stat.Dev), stat.Ino)
}

func hasExclusiveFlock(scanner *bufio.Scanner, pid int, dev, inode uint64) bool {
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) != 8 || fields[1] != "FLOCK" || fields[2] != "ADVISORY" || fields[3] != "WRITE" || fields[4] != strconv.Itoa(pid) {
			continue
		}
		identity := strings.Split(fields[5], ":")
		if len(identity) != 3 {
			continue
		}
		major, majorErr := strconv.ParseUint(identity[0], 16, 32)
		minor, minorErr := strconv.ParseUint(identity[1], 16, 32)
		ino, inodeErr := strconv.ParseUint(identity[2], 10, 64)
		if majorErr == nil && minorErr == nil && inodeErr == nil && unix.Mkdev(uint32(major), uint32(minor)) == dev && ino == inode {
			return true
		}
	}
	return false
}

func (s *Systemd) waitForOwnership(ctx context.Context, profile string) error {
	ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
	for {
		unit, err := s.properties(ctx)
		if err != nil || !s.matches(unit) || unit["ActiveState"] != "active" {
			return errors.New("the Grove user service did not stay active")
		}
		if s.owns(unit, profile) {
			return nil
		}
		select {
		case <-ctx.Done():
			return errors.New("the Grove service did not acquire the sync profile")
		case <-tick.C:
		}
	}
}

func (s *Systemd) State(ctx context.Context, profile, registry string, mode daemon.Mode) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	unit, err := s.properties(ctx)
	if err != nil {
		return "", err
	}
	if !s.matches(unit) || !s.matchesFiles(profile, registry, mode) {
		return "", errors.New("the Grove user service is unavailable")
	}
	if unit["ActiveState"] == "active" && !s.owns(unit, profile) {
		return "", errors.New("the running service could not be verified")
	}
	return unit["ActiveState"], nil
}

func (s *Systemd) properties(ctx context.Context) (map[string]string, error) {
	out, err := s.command(ctx, "show", "--property=Id,LoadState,FragmentPath,DropInPaths,ActiveState,NeedDaemonReload,UnitFileState,MainPID", filepath.Base(s.unitPath))
	if err != nil && !bytes.Contains(out, []byte("LoadState=not-found\n")) {
		return nil, err
	}
	result := make(map[string]string)
	for line := range strings.SplitSeq(string(out), "\n") {
		key, value, ok := strings.Cut(line, "=")
		if ok {
			result[key] = value
		}
	}
	return result, nil
}

func (s *Systemd) ensureConfig(profile, registry string, mode daemon.Mode) error {
	if cfg, err := daemon.LoadConfig(s.configPath); err == nil && cfg.Desktop && cfg.ProfileDir == profile && cfg.RegistryDir == registry && cfg.Mode == mode {
		return nil
	}
	data, err := json.MarshalIndent(struct {
		Desktop  bool        `json:"desktop"`
		Version  int         `json:"version"`
		Profile  string      `json:"profile_dir"`
		Registry string      `json:"registry_dir"`
		Mode     daemon.Mode `json:"mode"`
	}{Desktop: true, Version: 1, Profile: profile, Registry: registry, Mode: mode}, "", "  ")
	if err != nil {
		return errors.New("cannot encode desktop daemon configuration")
	}
	if err := installFile(s.configPath, append(data, '\n')); err != nil {
		return errors.New("cannot install desktop daemon configuration; check for an existing desktop instance")
	}
	cfg, err := daemon.LoadConfig(s.configPath)
	if err != nil || cfg.ProfileDir != profile || cfg.RegistryDir != registry || cfg.Mode != mode {
		return errors.New("desktop daemon configuration could not be verified")
	}
	return nil
}

func (s *Systemd) unitContent() []byte {
	quote := func(value string) string {
		return strconv.Quote(strings.ReplaceAll(value, "%", "%%"))
	}
	line := "ExecStart=:" + quote(s.binary) + " --config " + quote(s.configPath)
	return []byte(strings.Replace(systemd.Template, `ExecStart="/usr/bin/groved" --config "%E/grove/daemons/%i.json"`, line, 1))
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
		return errors.New("another systemd unit is using the desktop instance")
	} else if !errors.Is(err, os.ErrNotExist) {
		return errors.New("cannot inspect desktop user unit")
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return errors.New("cannot create user unit directory")
	}
	file, err := os.CreateTemp(dir, ".grove-desktop-*")
	if err != nil {
		return errors.New("cannot stage desktop user unit")
	}
	defer func() { _ = os.Remove(file.Name()) }()
	_, writeErr := file.Write(content)
	if err := errors.Join(writeErr, file.Sync(), file.Close()); err != nil {
		return errors.New("cannot save desktop user unit")
	}
	if err := os.Link(file.Name(), path); err != nil {
		return errors.New("cannot install desktop user unit")
	}
	parent, err := os.Open(dir)
	if err != nil {
		return errors.New("cannot open user unit directory")
	}
	if err := errors.Join(parent.Sync(), parent.Close()); err != nil {
		return errors.New("cannot sync user unit directory")
	}
	return nil
}

func managerCommand(ctx context.Context, action string, args ...string) ([]byte, error) {
	out, err := exec.CommandContext(ctx, "systemctl", append([]string{"--user", "--no-pager", action}, args...)...).Output()
	if err != nil {
		return out, errors.New("systemd " + action + " failed")
	}
	return out, nil
}
