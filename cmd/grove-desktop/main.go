//go:build linux && grove_desktop

package main

import (
	"context"
	"embed"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"

	"github.com/torfstack/grove/internal/auth"
	"github.com/torfstack/grove/internal/browser"
	"github.com/torfstack/grove/internal/desktop"
	"github.com/torfstack/grove/internal/syncengine"
	"github.com/torfstack/grove/internal/tray"
	"github.com/torfstack/grove/internal/userpaths"
	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.org/x/oauth2/google"
)

//go:embed assets/*
var assets embed.FS

//go:embed launcher.png
var launcherIcon []byte

type Desktop struct {
	number     int
	clientPath string
	setup      *desktop.Setup
	app        *application.App
	session    *desktopSession
}

func configuredClient(override, installed string) string {
	if override != "" {
		return override
	}
	if _, err := os.Lstat(installed); errors.Is(err, os.ErrNotExist) {
		return ""
	}
	return installed
}

func (d *Desktop) SignIn(ctx context.Context, twoWay, chooseFile bool) (bool, error) {
	path := d.clientPath
	if chooseFile {
		selected, err := d.app.Dialog.OpenFile().SetTitle("Choose Google desktop OAuth client JSON").
			AddFilter("JSON files", "*.json").PromptForSingleSelection()
		if err != nil || selected == "" {
			return false, err
		}
		path = selected
	} else {
		info, err := os.Stat(path)
		if !filepath.IsAbs(path) || err != nil || !info.Mode().IsRegular() {
			//nolint:staticcheck // Wails displays this complete message directly to the user.
			return false, errors.New("Google sign-in is not configured correctly. Choose a Google desktop client file or contact the package provider.")
		}
	}
	if err := d.setup.SignIn(ctx, path, twoWay); err != nil {
		return false, err
	}
	return true, nil
}

func (d *Desktop) Destination() (string, error) {
	return d.app.Dialog.OpenFile().SetTitle("Choose an empty sync folder").
		CanChooseDirectories(true).CanCreateDirectories(true).CanChooseFiles(false).PromptForSingleSelection()
}

func (d *Desktop) Browse(ctx context.Context) (syncengine.FolderTree, error) {
	return d.setup.Browse(ctx)
}

func (d *Desktop) Start(ctx context.Context, req desktop.Request) error {
	err := d.setup.Start(ctx, req)
	d.session.ensureTray()
	return err
}
func (d *Desktop) Retry(ctx context.Context) error {
	err := d.setup.Retry(ctx)
	d.session.ensureTray()
	return err
}
func (d *Desktop) Status(ctx context.Context) desktop.Status {
	view := d.setup.Status(ctx)
	view.AccountNumber = d.number
	view.HasGoogleClient = d.clientPath != ""
	return view
}

func (d *Desktop) Account(ctx context.Context) (desktop.Account, error) { return d.setup.Account(ctx) }
func (d *Desktop) Disconnect(ctx context.Context, reviewed desktop.Account, confirmed bool) error {
	return d.afterDetach(d.setup.Disconnect(ctx, reviewed, confirmed))
}
func (d *Desktop) Reset(ctx context.Context, reviewed desktop.Account, confirmed bool) error {
	return d.afterDetach(d.setup.Reset(ctx, reviewed, confirmed))
}
func (d *Desktop) afterDetach(err error) error {
	if profile, readErr := d.setup.TrayProfile(); readErr == nil && profile == "" {
		d.session.stopTray()
	}
	return err
}
func (d *Desktop) Change(ctx context.Context, key string, c desktop.Change) error {
	return d.setup.ChangeForConnection(ctx, key, c)
}
func (d *Desktop) Ignore(ctx context.Context, draft *string) (syncengine.IgnorePreview, error) {
	return d.setup.Ignore(ctx, draft)
}
func (d *Desktop) Shortcuts(ctx context.Context) ([]syncengine.ShortcutChoice, error) {
	return d.setup.Shortcuts(ctx)
}
func (d *Desktop) Folders(ctx context.Context) (desktop.FolderSettings, error) {
	return d.setup.Folders(ctx)
}

func (d *Desktop) Conflicts(ctx context.Context) ([]desktop.ConflictReview, error) {
	return d.setup.Conflicts(ctx)
}

func (d *Desktop) Activity(key string) ([]syncengine.Activity, error) {
	return d.setup.ActivityForConnection(key)
}

func (d *Desktop) BrowseShared(ctx context.Context, key string, trail []string) ([]syncengine.SharedItem, error) {
	return d.setup.BrowseShared(ctx, key, trail)
}
func (d *Desktop) PreviewShared(ctx context.Context, key string, trail []string) (syncengine.SharedPreview, error) {
	return d.setup.PreviewShared(ctx, key, trail)
}
func (d *Desktop) OpenShared(ctx context.Context, key string, trail []string) error {
	return d.setup.OpenShared(ctx, key, trail, "", browser.Open)
}
func (d *Desktop) OpenSharedLocal(ctx context.Context, key, choice string) error {
	if choice == "" {
		return errOpenFolder
	}
	return d.setup.OpenShared(ctx, key, nil, choice, func(ctx context.Context, path string) error {
		cmd, err := launchFolder(ctx, path)
		if err != nil {
			return err
		}
		return awaitFolderLaunch(cmd)
	})
}

func (d *Desktop) OpenShortcut(ctx context.Context, key, shortcut string) error {
	return d.setup.OpenShortcut(ctx, key, shortcut, browser.Open)
}
func (d *Desktop) OpenFolder(ctx context.Context, key string) error {
	var cmd *exec.Cmd
	err := d.setup.OpenFolder(ctx, key, func(ctx context.Context, path string) (err error) {
		cmd, err = launchFolder(ctx, path)
		return err
	})
	if cmd == nil {
		return err
	}
	return errors.Join(err, awaitFolderLaunch(cmd))
}

var errOpenFolder = errors.New("cannot open the local sync folder")

func launchFolder(ctx context.Context, path string) (*exec.Cmd, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(context.WithoutCancel(ctx), "xdg-open", path)
	if err := cmd.Start(); err != nil {
		return nil, errOpenFolder
	}
	return cmd, nil
}

func awaitFolderLaunch(cmd *exec.Cmd) error {
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()

	// xdg-open can run the file manager in the foreground.
	timer := time.NewTimer(250 * time.Millisecond)
	defer timer.Stop()
	select {
	case err := <-done:
		if err != nil {
			return errOpenFolder
		}
	case <-timer.C:
	}
	return nil
}

func (d *Desktop) OpenOtherAccount(ctx context.Context) error {
	binary, err := os.Executable()
	if err != nil {
		return err
	}
	args := []string{"--user", "--quiet", "--collect", "--property=Type=exec"}
	for _, key := range []string{"XDG_CONFIG_HOME", "XDG_STATE_HOME", "GROVE_GOOGLE_CLIENT_FILE", "DISPLAY", "WAYLAND_DISPLAY", "GDK_BACKEND"} {
		if _, ok := os.LookupEnv(key); ok {
			args = append(args, "--setenv="+key)
		}
	}
	args = append(args, "--", binary, "--account", strconv.Itoa(3-d.number))
	if err := exec.CommandContext(ctx, "systemd-run", args...).Run(); err != nil {
		return errors.New("cannot open the other account")
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	number := flag.Int("account", 1, "desktop account (1 or 2)")
	openStatus := flag.Bool("status", false, "show sync status")
	trayOnly := flag.Bool("tray-only", false, "show the status icon without opening a window")
	version := flag.Bool("version", false, "show the desktop version")
	flag.Parse()
	if flag.NArg() != 0 {
		return errors.New("unexpected positional argument")
	}
	if *version {
		_, err := fmt.Println(desktop.Version())
		return err
	}
	dir, err := userpaths.ConfigHome()
	if err != nil {
		return errors.New("cannot determine the user configuration directory")
	}
	binary, err := os.Executable()
	if err != nil {
		return errors.New("cannot resolve the desktop application location")
	}
	state, err := userpaths.StateHome()
	if err != nil {
		return err
	}
	setup, err := desktop.NewAccount(dir, state, filepath.Join(filepath.Dir(binary), "groved"), *number, auth.Service{
		Flow: auth.Flow{Endpoint: google.Endpoint, OpenBrowser: browser.Open, RequireBrowser: true},
	}, syncengine.Service{})
	if err != nil {
		return err
	}
	if *trayOnly {
		profile, err := setup.TrayProfile()
		if err != nil || profile == "" {
			return err
		}
	}
	session := newDesktopSession(setup, !*trayOnly)
	session.title = "Grove · Account " + strconv.Itoa(*number)
	defer session.stop()
	service := &Desktop{
		number: *number, setup: setup, session: session,
		clientPath: configuredClient(os.Getenv("GROVE_GOOGLE_CLIENT_FILE"), "/usr/share/grove/google-client.json"),
	}
	service.app = application.New(application.Options{
		Name:     "Grove",
		Icon:     launcherIcon,
		Linux:    application.LinuxOptions{ApplicationID: "org.grove.Desktop"},
		Services: []application.Service{application.NewService(service)},
		Assets:   application.AssetOptions{Handler: application.BundledAssetFileServer(assets)},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID:       "org.grove.Desktop.p" + tray.Identity(setup.ConfigDir()),
			AdditionalData: map[string]string{"tray-only": strconv.FormatBool(*trayOnly), "status": strconv.FormatBool(*openStatus)},
			OnSecondInstanceLaunch: func(data application.SecondInstanceData) {
				if data.AdditionalData["tray-only"] != "true" {
					if data.AdditionalData["status"] == "true" {
						session.statusRequested.Store(true)
					}
					session.requestOpen()
				}
			},
		},
	})
	session.attach(service.app)
	return service.app.Run()
}

func (d *Desktop) ExportDiagnostics(ctx context.Context) (string, error) {
	return d.setup.ExportDiagnostics(ctx)
}
