//go:build linux && grove_desktop

package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"

	"github.com/torfstack/grove/internal/auth"
	"github.com/torfstack/grove/internal/browser"
	"github.com/torfstack/grove/internal/desktop"
	"github.com/torfstack/grove/internal/syncengine"
	"github.com/torfstack/grove/internal/tray"
	"github.com/torfstack/grove/internal/userpaths"
	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.org/x/oauth2/google"
)

type Desktop struct {
	number     int
	clientPath string
	setup      *desktop.Setup
	app        *application.App
	session    *desktopSession
}

func (d *Desktop) Destination() (string, error) { return d.chooseDestination() }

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

const folderOpener = "xdg-open"
