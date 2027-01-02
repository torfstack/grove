//go:build grove_desktop && grove_sync && !grove_preview

package main

import (
	"context"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/torfstack/grove/internal/desktop"
	"github.com/torfstack/grove/internal/tray"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

type macMenuState struct {
	key, headline, icon, toggle string
	sync, stop, finishStop      bool
}

func menuState(memory *tray.Memory, status desktop.MacMenuStatus) macMenuState {
	if status.Stage == "setup" {
		return macMenuState{headline: "Set up Grove", icon: "grove-idle"}
	}
	if status.ConnectionKey == "" || (status.Service != "active" && status.Service != "inactive") {
		return macMenuState{headline: "Check Grove status", icon: "grove-attention"}
	}
	next, view := tray.Reduce(*memory, tray.Sample{Status: status.Sync}, tray.ServiceState{}, tray.Options{Name: appName, ProfileDir: status.ConnectionKey})
	*memory = next
	headline, _, _ := strings.Cut(view.TooltipText, "\n")
	state := macMenuState{key: status.ConnectionKey, headline: headline, icon: view.IconName}
	if status.Service == "inactive" && status.Sync.Owner == "inactive" && status.CanUnload {
		state.stop = true
		state.finishStop = true
	}
	if status.Service != "active" || status.Sync.Owner != "active" {
		return state
	}
	state.stop = true
	if status.Stage == "ready" {
		state.toggle = "pause"
		if status.Paused {
			state.toggle = "resume"
		}
		last := status.Sync.LastRecorded
		manualRun := last != nil && last.Manual && last.Phase == "syncing"
		state.sync = !status.Paused && !status.Queued && !manualRun
	}
	return state
}

type macMenu struct {
	d                           *Desktop
	window                      *application.WebviewWindow
	item                        *application.SystemTray
	headline, toggle, now, stop *application.MenuItem
	current                     atomic.Pointer[macMenuState]
	actions                     chan menuRequest
}

type menuRequest struct{ key, action string }

func (m *macMenu) open() {
	application.InvokeAsync(func() {
		m.d.app.Show()
		if m.window.IsMinimised() {
			m.window.UnMinimise()
		}
		m.window.Show()
		m.window.Focus()
	})
}

func (m *macMenu) command(action string) func(*application.Context) {
	return func(*application.Context) {
		state := m.current.Load()
		if state == nil || state.key == "" {
			return
		}
		name := action
		if name == "toggle" {
			name = state.toggle
		}
		if name == "" || name == "stop" && !state.stop || name == "sync" && !state.sync {
			return
		}
		select {
		case m.actions <- menuRequest{state.key, name}:
		default:
		}
	}
}

func (m *macMenu) install() {
	app := m.d.app
	menu := app.Menu.New()
	m.headline = menu.Add("Grove").SetEnabled(false)
	menu.Add("Open account " + strconv.Itoa(m.d.number)).OnClick(func(*application.Context) { m.open() })
	menu.AddSeparator()
	menu.Add("Open account " + strconv.Itoa(3-m.d.number)).OnClick(func(*application.Context) {
		if err := m.d.OpenOtherAccount(app.Context()); err != nil {
			app.Dialog.Error().SetTitle("Grove").SetMessage("Cannot open the other account.").Show()
		}
	})
	m.now = menu.Add("Sync now").SetEnabled(false).OnClick(m.command("sync"))
	m.toggle = menu.Add("Pause sync").SetEnabled(false).OnClick(m.command("toggle"))
	m.stop = menu.Add("Stop background sync").SetEnabled(false).OnClick(m.command("stop"))
	menu.AddSeparator()
	menu.Add("Quit Grove (keep syncing)").OnClick(func(*application.Context) { app.Quit() })
	m.item = app.SystemTray.New().SetTemplateIcon(tray.TemplateIcon("grove-idle")).SetMenu(menu)
	m.item.SetLabel(strconv.Itoa(m.d.number))
	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) { go m.run(app.Context()) })
}

func (m *macMenu) display(state macMenuState) {
	previous := m.current.Swap(&state)
	if previous != nil && *previous == state {
		return
	}
	m.item.SetTemplateIcon(tray.TemplateIcon(state.icon))
	m.item.SetTooltip("Grove · Account " + strconv.Itoa(m.d.number) + " · " + state.headline)
	m.headline.SetLabel(state.headline)
	label := "Pause sync"
	if state.toggle == "resume" {
		label = "Resume sync"
	}
	m.toggle.SetLabel(label).SetEnabled(state.toggle != "")
	m.now.SetEnabled(state.sync)
	stopLabel := "Stop background sync"
	if state.finishStop {
		stopLabel = "Finish stopping sync"
	}
	m.stop.SetLabel(stopLabel).SetEnabled(state.stop)
}

func (m *macMenu) run(ctx context.Context) {
	ticker := time.NewTicker(4 * time.Second)
	defer ticker.Stop()
	var memory tray.Memory
	for ctx.Err() == nil {
		state := menuState(&memory, m.d.setup.MenuStatus(ctx))
		application.InvokeAsync(func() {
			if ctx.Err() == nil {
				m.display(state)
			}
		})
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		case request := <-m.actions:
			var err error
			if request.action == "stop" {
				err = m.d.setup.StopForConnection(ctx, request.key)
			} else {
				err = m.d.setup.ChangeForConnection(ctx, request.key, desktop.Change{Action: request.action})
			}
			if ctx.Err() != nil {
				return
			}
			if err != nil {
				m.d.app.Dialog.Error().SetTitle("Grove").SetMessage("Could not change background sync. Open Grove to check the service and try again.").Show()
			}
			m.window.ExecJS("window.dispatchEvent(new Event('grove-status'))")
		}
	}
}
