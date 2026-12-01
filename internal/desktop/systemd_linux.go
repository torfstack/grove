package desktop

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/torfstack/grove/contrib/systemd"
	"github.com/torfstack/grove/internal/daemon"
	"github.com/torfstack/grove/internal/privatefs"
)

const unitName = "groved@desktop.service"

type Systemd struct {
	unitPath   string
	configPath string
	binary     string
	command    func(context.Context, string, ...string) ([]byte, error)
	verify     func(int, string, string, string) bool
}

func NewSystemd(configDir, binary string) (*Systemd, error) {
	if !filepath.IsAbs(configDir) || !filepath.IsAbs(binary) || filepath.Base(binary) != "groved" {
		return nil, errors.New("absolute config directory and groved executable are required")
	}
	return &Systemd{
		unitPath:   filepath.Join(configDir, "systemd", "user", unitName),
		configPath: filepath.Join(configDir, "grove", "daemons", "desktop.json"),
		binary:     binary,
		command:    managerCommand,
		verify:     ownsRunningProfile,
	}, nil
}

func (s *Systemd) ValidateDestination(destination string) error {
	for _, path := range []string{s.configPath, s.unitPath} {
		dir, err := privatefs.Canonical(filepath.Dir(path))
		if err != nil {
			return err
		}
		for _, pair := range [][2]string{{destination, dir}, {dir, destination}} {
			relative, err := filepath.Rel(pair[0], pair[1])
			if err == nil && (relative == "." || filepath.IsLocal(relative)) {
				return errors.New("destination overlaps desktop service files")
			}
		}
	}
	return nil
}

func (s *Systemd) Ensure(ctx context.Context, profile string, atLogin bool) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if info, err := os.Stat(s.binary); err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 {
		return errors.New("install the grove desktop app alongside groved")
	}
	unit, err := s.properties(ctx)
	if err != nil {
		return err
	}
	if !s.canInstall(unit) {
		return errors.New("another systemd unit is using the desktop instance")
	}
	if unit["ActiveState"] == "active" {
		if !s.matches(unit) || !s.matchesFiles(profile) || !s.owns(unit, profile) {
			return errors.New("cannot verify the running Grove user service")
		}
	}
	if err := s.ensureConfig(profile); err != nil {
		return err
	}
	content := s.unitContent()
	if err := installFile(s.unitPath, content); err != nil {
		return err
	}
	if _, err := s.command(ctx, "daemon-reload"); err != nil {
		return err
	}
	unit, err = s.properties(ctx)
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
	if unit["ActiveState"] != "active" {
		return errors.New("the Grove user service did not stay active")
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

func (s *Systemd) matchesFiles(profile string) bool {
	info, err := os.Lstat(s.unitPath)
	if err != nil || !info.Mode().IsRegular() {
		return false
	}
	unit, err := os.ReadFile(s.unitPath)
	if err != nil || !bytes.Equal(unit, s.unitContent()) {
		return false
	}
	cfg, err := daemon.LoadConfig(s.configPath)
	return err == nil && cfg.ProfileDir == profile && cfg.Mode == daemon.ModeDownload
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
	active, err := privatefs.ProbeLease(filepath.Join(profile, "daemon.lock"))
	return err == nil && active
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

func (s *Systemd) State(ctx context.Context, profile string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	unit, err := s.properties(ctx)
	if err != nil {
		return "", err
	}
	if !s.matches(unit) || !s.matchesFiles(profile) {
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

func (s *Systemd) ensureConfig(profile string) error {
	data, err := json.MarshalIndent(struct {
		Version int         `json:"version"`
		Profile string      `json:"profile_dir"`
		Mode    daemon.Mode `json:"mode"`
	}{Version: 1, Profile: profile, Mode: daemon.ModeDownload}, "", "  ")
	if err != nil {
		return errors.New("cannot encode desktop daemon configuration")
	}
	if err := installFile(s.configPath, append(data, '\n')); err != nil {
		return errors.New("cannot install desktop daemon configuration; check for an existing desktop instance")
	}
	cfg, err := daemon.LoadConfig(s.configPath)
	if err != nil || cfg.ProfileDir != profile || cfg.Mode != daemon.ModeDownload {
		return errors.New("desktop daemon configuration could not be verified")
	}
	return nil
}

func (s *Systemd) unitContent() []byte {
	quote := func(value string) string {
		return strconv.Quote(strings.NewReplacer("%", "%%", "$", "$$").Replace(value))
	}
	line := "ExecStart=" + quote(s.binary) + " --config " + quote(s.configPath)
	return []byte(strings.Replace(systemd.Template, `ExecStart="/usr/bin/groved" --config "%h/.config/grove/daemons/%i.json"`, line, 1))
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
