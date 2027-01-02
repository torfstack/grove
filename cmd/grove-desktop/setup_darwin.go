//go:build grove_desktop && !grove_preview

package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"

	"github.com/torfstack/grove/internal/auth"
	"github.com/torfstack/grove/internal/browser"
	"github.com/torfstack/grove/internal/desktop"
	"github.com/torfstack/grove/internal/syncengine"
	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.org/x/oauth2/google"
)

type Desktop struct {
	number     int
	clientPath string
	setup      *desktop.Setup
	app        *application.App
}

type SetupView struct {
	desktop.Status
	ReviewOnly bool
	MacSync    bool
	ManualLoad bool
}

func (d *Desktop) Status(ctx context.Context) SetupView {
	view := d.setup.Status(ctx)
	if !syncEnabled && view.Stage != "setup" && view.Stage != "error" {
		view = desktop.Status{Stage: "error", Message: "Open the sync-enabled Grove app to manage this connection."}
	}
	if syncEnabled {
		view.AccountNumber = d.number
	}
	view.HasGoogleClient = d.clientPath != ""
	return SetupView{Status: view, ReviewOnly: !syncEnabled, MacSync: syncEnabled, ManualLoad: syncEnabled && d.setup.NeedsManualLoad(ctx, view)}
}

func (d *Desktop) Destination() (string, error) {
	path, err := d.chooseDestination()
	if err != nil || path == "" {
		return "", err
	}
	return d.setup.ReviewDestination(path)
}

func newSetupDesktop(executable string, number int) (*Desktop, error) {
	flow := auth.Flow{Endpoint: google.Endpoint, OpenBrowser: browser.Open, RequireBrowser: true}
	setup, err := desktop.NewMacAccount(executable, number, auth.Service{Flow: flow}, syncengine.Service{})
	if err != nil {
		return nil, err
	}
	client := filepath.Join(filepath.Dir(executable), "..", "Resources", "google-client.json")
	return &Desktop{number: number, setup: setup, clientPath: configuredClient(os.Getenv("GROVE_GOOGLE_CLIENT_FILE"), client)}, nil
}

func main() {
	exe, err := os.Executable()
	if err != nil {
		log.Fatal("Cannot locate Grove Setup")
	}
	account := flag.Int("account", 1, "desktop account (1 or 2)")
	smoke := flag.Bool("smoke", false, "verify the Mac window and exit")
	flag.Parse()
	if flag.NArg() != 0 || (!syncEnabled && *account != 1) {
		log.Fatal("invalid Grove launch options")
	}
	d, err := newSetupDesktop(exe, *account)
	if err != nil {
		log.Fatal(err)
	}
	opts := application.Options{
		Name: appName, Icon: launcherIcon,
		Mac:      application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: !syncEnabled},
		Assets:   application.AssetOptions{Handler: application.BundledAssetFileServer(assets)},
		Services: []application.Service{application.NewService(d)},
	}
	title := appName
	if syncEnabled {
		title += " · Account " + strconv.Itoa(d.number)
	}
	window := companionWindow(title, true)
	if *smoke {
		window.JS = fmt.Sprintf(`(async () => {
 const { Events } = await import("/wails/runtime.js");
 while ((%t && document.getElementById("account-label")?.textContent !== "Account %d") || !document.getElementById("connect")?.getClientRects().length || !document.getElementById("signin").textContent.includes("Keychain")) {
 await new Promise(resolve => setTimeout(resolve, 50));
 }
 await Events.Emit("setup-ready");
 })();`, syncEnabled, d.number)
	}
	ready := func() {
		fmt.Println("Grove setup ready")
		if syncEnabled {
			d.app.KeyBinding.Process("Cmd+Q", nil)
		} else {
			d.app.Quit()
		}
	}
	d.attach(opts, window, *smoke, ready)
	if err := d.app.Run(); err != nil {
		log.Fatal(err)
	}
}
