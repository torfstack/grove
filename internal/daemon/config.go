package daemon

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
	"unicode/utf8"

	"github.com/torfstack/grove/internal/drive"
	"github.com/torfstack/grove/internal/privatefs"
	"github.com/torfstack/grove/internal/syncengine"
)

type Mode string

const (
	ModeDownload Mode = "download"
	ModeTwoWay   Mode = "two-way"
)

type Config struct {
	Limits             drive.Limits
	Desktop            bool
	Paused             bool
	RequestID          uint64
	RemotePollInterval time.Duration
	WatchLocal         bool
	ConfigPath         string
	ProfileDir         string
	RegistryDir        string
	Mode               Mode
	Interval           time.Duration
}

func configError(field string) error { return fmt.Errorf("invalid daemon configuration: %s", field) }

func LoadConfig(path string) (Config, error) {
	if !filepath.IsAbs(path) {
		return Config{}, configError("absolute config path required")
	}
	parent, err := privatefs.Canonical(filepath.Dir(path))
	if err != nil {
		return Config{}, configError("config path")
	}
	path = filepath.Join(parent, filepath.Base(path))
	if err := privatefs.OutsideGit(path); err != nil {
		return Config{}, configError("config must be outside Git")
	}
	f, err := openConfig(path)
	if err != nil {
		return Config{}, err
	}
	data, readErr := io.ReadAll(io.LimitReader(f, 64*1024+1))
	closeErr := f.Close()
	if readErr != nil || closeErr != nil {
		return Config{}, configError("cannot read file")
	}
	if len(data) > 64*1024 || !utf8.Valid(data) {
		return Config{}, configError("file size or encoding")
	}
	fields, err := configFields(data)
	if err != nil {
		return Config{}, err
	}
	return fields.config(path)
}

type configValues map[string]json.RawMessage

func (fields configValues) readString(key string) (string, error) {
	raw := fields[key]
	if len(raw) == 0 || raw[0] != '"' {
		return "", configError(key)
	}
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return "", configError(key)
	}
	return value, nil
}

func (fields configValues) config(path string) (Config, error) {
	var version int
	if err := json.Unmarshal(fields["version"], &version); err != nil || version != 1 {
		return Config{}, configError("version")
	}
	profile, err := fields.readString("profile_dir")
	if err != nil || !filepath.IsAbs(profile) {
		return Config{}, configError("profile_dir")
	}
	profile, err = privatefs.Canonical(profile)
	if err != nil {
		return Config{}, configError("profile_dir")
	}
	if err := privatefs.OutsideGit(profile); err != nil {
		return Config{}, configError("profile must be outside Git")
	}
	var registry string
	if _, exists := fields["registry_dir"]; exists {
		registry, err = fields.readString("registry_dir")
		if err != nil || !filepath.IsAbs(registry) {
			return Config{}, configError("registry_dir")
		}
		registry, err = privatefs.Canonical(registry)
		if err != nil || privatefs.OutsideGit(registry) != nil {
			return Config{}, configError("registry_dir")
		}
	}
	mode, err := fields.readString("mode")
	if err != nil || Mode(mode) != ModeDownload && Mode(mode) != ModeTwoWay {
		return Config{}, configError("mode")
	}
	cfg := Config{ConfigPath: path, ProfileDir: profile, RegistryDir: registry, Mode: Mode(mode)}
	if err := fields.schedule(&cfg); err != nil {
		return Config{}, err
	}
	if err := fields.desktopOptions(&cfg); err != nil {
		return Config{}, err
	}
	if cfg.WatchLocal && !localWatchSupported(cfg.Desktop) {
		return Config{}, configError("watch_local is unavailable for this configuration")
	}
	return cfg, nil
}

func (fields configValues) duration(key string, minimum, fallback time.Duration) (time.Duration, error) {
	if _, ok := fields[key]; !ok {
		return fallback, nil
	}
	text, err := fields.readString(key)
	if err != nil {
		return 0, err
	}
	value, err := time.ParseDuration(text)
	if err != nil || value < minimum {
		return 0, configError(key)
	}
	return value, nil
}

func (fields configValues) schedule(cfg *Config) error {
	var err error
	cfg.Interval, err = fields.duration("interval", time.Second, 5*time.Minute)
	if err != nil {
		return err
	}

	if raw, exists := fields["watch_local"]; exists {
		if string(raw) != "true" && string(raw) != "false" {
			return configError("watch_local")
		}
		cfg.WatchLocal = string(raw) == "true"
	}
	cfg.RemotePollInterval, err = fields.duration("remote_poll_interval", 10*time.Second, 0)
	return err
}

func (fields configValues) desktopOptions(cfg *Config) error {
	var desktop, paused bool
	var id uint64
	if raw, ok := fields["desktop"]; ok {
		if string(raw) != "true" || (cfg.WatchLocal && cfg.Mode != ModeTwoWay) || cfg.RemotePollInterval != 0 || cfg.RegistryDir == "" {
			return configError("desktop")
		}
		desktop = true
	}
	if raw, ok := fields["paused"]; ok {
		if !desktop || (string(raw) != "true" && string(raw) != "false") {
			return configError("paused")
		}
		paused = string(raw) == "true"
	}
	if raw, ok := fields["request_id"]; ok {
		if !desktop || string(raw) == "null" || json.Unmarshal(raw, &id) != nil {
			return configError("request_id")
		}
	}
	var limits drive.Limits
	for key, target := range map[string]*int64{"upload_kib_s": &limits.UploadKiB, "download_kib_s": &limits.DownloadKiB} {
		if raw, ok := fields[key]; ok {
			if !desktop || string(raw) == "null" || json.Unmarshal(raw, target) != nil || !limits.Valid() {
				return configError(key)
			}
		}
	}
	cfg.Desktop, cfg.Paused = desktop, paused
	cfg.RequestID, cfg.Limits = id, limits
	return nil
}

func configFields(data []byte) (configValues, error) {
	d := json.NewDecoder(bytes.NewReader(data))
	token, err := d.Token()
	if err != nil || token != json.Delim('{') {
		return nil, configError("JSON object required")
	}
	fields := configValues{}
	for d.More() {
		token, err := d.Token()
		if err != nil {
			return nil, configError("JSON")
		}
		key, ok := token.(string)
		if !ok {
			return nil, configError("JSON")
		}
		switch key {
		case "upload_kib_s", "download_kib_s", "desktop", "paused", "request_id", "version", "profile_dir", "registry_dir", "mode", "interval", "watch_local", "remote_poll_interval":
		default:
			return nil, configError("unknown field")
		}
		if _, exists := fields[key]; exists {
			return nil, configError("duplicate field")
		}
		var value json.RawMessage
		if err := d.Decode(&value); err != nil {
			return nil, configError("JSON")
		}
		fields[key] = value
	}
	if _, err := d.Token(); err != nil {
		return nil, configError("JSON")
	}
	if err := d.Decode(new(any)); err != io.EOF {
		return nil, configError("trailing data")
	}
	return fields, nil
}

func withinPath(parent, path string) bool {
	rel, err := filepath.Rel(parent, path)
	return err == nil && (rel == "." || filepath.IsLocal(rel))
}

func ValidateProfileConfig(cfg Config, summary syncengine.ProfileSummary) error {
	if withinPath(summary.Binding.LocalDir, cfg.ConfigPath) {
		return configError("config is inside destination")
	}
	info, err := os.Stat(cfg.ConfigPath)
	if err != nil {
		return configError("cannot inspect config")
	}
	for _, name := range []string{"state.json", "profile.lock", "daemon.lock", "daemon-status.json", "activity.json"} {
		reserved := filepath.Join(cfg.ProfileDir, name)
		canonical, err := privatefs.Canonical(reserved)
		if err != nil {
			return configError("reserved record")
		}
		if cfg.ConfigPath == canonical {
			return configError("reserved record")
		}
		other, err := os.Stat(reserved)
		if err == nil && os.SameFile(info, other) {
			return configError("reserved record alias")
		}
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return configError("cannot inspect reserved record")
		}
	}
	if cfg.Mode == ModeTwoWay && !summary.PopulationComplete {
		return configError("two-way requires populated profile")
	}
	return nil
}
