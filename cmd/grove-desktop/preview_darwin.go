//go:build grove_preview

package main

import (
	"flag"
	"log"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const previewKey = "simulated-account"
const previewFolder = "/Users/Alex/Grove"

type Desktop struct{ now time.Time }

func (d *Desktop) Account() map[string]string {
	return map[string]string{"ConnectionKey": previewKey, "Destination": previewFolder, "Email": "alex@example.invalid"}
}

func (d *Desktop) Status() map[string]any {
	return map[string]any{
		"AccountNumber": 1, "ConnectionKey": previewKey, "Destination": previewFolder,
		"Stage": "ready", "Service": "active", "TwoWay": true, "IntervalSeconds": 300,
		"Limits": map[string]int{"UploadKiB": 0, "DownloadKiB": 0},
		"Sync": map[string]any{
			"owner": "active", "profile_state": "available", "profile": map[string]bool{"population_complete": true},
			"last_recorded": map[string]any{
				"phase": "waiting", "outcome": "completed", "attempt_finished_at": d.now.Add(-time.Minute),
				"next_attempt_at": d.now.Add(4 * time.Minute),
				"counts":          map[string]int{"downloaded": 2, "uploaded": 1, "updated": 0},
			},
		},
	}
}

func (d *Desktop) Activity(key string) []map[string]string {
	if key != previewKey {
		return nil
	}
	row := func(minutes time.Duration, direction, path string) map[string]string {
		return map[string]string{"time": d.now.Add(-minutes * time.Minute).Format(time.RFC3339), "direction": direction, "path": path, "outcome": "completed"}
	}
	return []map[string]string{row(1, "download", "Coast.jpg"), row(2, "upload", "Proposal.pdf"), row(3, "download", "Budget.ods")}
}

func main() {
	smoke := flag.Bool("smoke", false, "verify preview navigation and exit")
	flag.Parse()
	app := application.New(application.Options{
		Name: "Grove Preview", Icon: launcherIcon,
		Mac:      application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
		Services: []application.Service{application.NewService(&Desktop{now: time.Now()})},
		Assets:   application.AssetOptions{Handler: application.BundledAssetFileServer(assets)},
	})
	window := companionWindow("Grove · Simulated account", true)
	if *smoke {
		configureSmoke(app, &window)
	}
	app.Window.NewWithOptions(window)
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
