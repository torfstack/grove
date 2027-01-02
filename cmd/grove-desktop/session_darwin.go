//go:build grove_desktop && grove_sync && !grove_preview

package main

import (
	"fmt"
	"sync/atomic"
	"time"

	"github.com/torfstack/grove/internal/tray"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

func (d *Desktop) attach(opts application.Options, window application.WebviewWindowOptions, smoke bool, ready func()) {
	m := &macMenu{d: d, actions: make(chan menuRequest, 1)}
	var testingReopen atomic.Bool
	reopen := func(source string) {
		m.open()
		if testingReopen.CompareAndSwap(true, false) {
			go m.checkVisibility(true, func() {
				fmt.Println("Reopened via " + source)
				ready()
			})
		}
	}
	opts.SingleInstance = &application.SingleInstanceOptions{
		UniqueID:               "com.torfstack.grove.p" + tray.Identity(d.setup.ConfigDir()),
		OnSecondInstanceLaunch: func(application.SecondInstanceData) { reopen("second launch") },
	}
	opts.KeyBindings = map[string]func(application.Window){
		"Cmd+W": func(w application.Window) { w.Close() },
		"Cmd+Q": func(application.Window) { d.app.Quit() },
	}
	d.app = application.New(opts)
	m.window = d.app.Window.NewWithOptions(window)
	m.window.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		event.Cancel()
		application.InvokeAsync(func() {
			m.window.Hide()
			if testingReopen.Load() {
				go m.checkVisibility(false, func() { fmt.Println("Grove window hidden") })
			}
		})
	})
	d.app.Event.OnApplicationEvent(events.Mac.ApplicationShouldHandleReopen, func(*application.ApplicationEvent) { reopen("LaunchServices") })
	m.install()
	if smoke {
		d.app.Event.On("setup-ready", func(*application.CustomEvent) {
			testingReopen.Store(true)
			d.app.KeyBinding.Process("Cmd+W", m.window)
		})
	}
}

func (m *macMenu) checkVisibility(visible bool, passed func()) {
	for range 100 {
		time.Sleep(50 * time.Millisecond)
		if m.window.IsVisible() == visible && (!visible || m.window.IsFocused()) && m.current.Load() != nil {
			passed()
			return
		}
	}
	fmt.Println("Window visibility check failed")
	m.d.app.Quit()
}
