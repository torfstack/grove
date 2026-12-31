//go:build linux && grove_desktop

package main

import (
	"context"
	"log"
	"sync"
	"sync/atomic"

	"github.com/torfstack/grove/internal/desktop"
	"github.com/torfstack/grove/internal/tray"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

type desktopSession struct {
	title           string
	ctx             context.Context
	cancel          context.CancelFunc
	setup           *desktop.Setup
	app             *application.App
	window          *application.WebviewWindow
	visible         bool
	openRequests    chan struct{}
	windowReady     chan struct{}
	openPending     atomic.Bool
	statusRequested atomic.Bool

	host       atomic.Bool
	mu         sync.Mutex
	running    bool
	trayCancel context.CancelFunc
	trayDone   chan struct{}
	workers    sync.WaitGroup
}

func newDesktopSession(setup *desktop.Setup, visible bool) *desktopSession {
	ctx, cancel := context.WithCancel(context.Background())
	return &desktopSession{
		ctx: ctx, cancel: cancel, setup: setup, visible: visible,
		openRequests: make(chan struct{}, 1), windowReady: make(chan struct{}),
	}
}

func (s *desktopSession) attach(app *application.App) {
	s.app = app
	s.window = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: s.title, URL: "/", Width: 460, Height: 560, MinWidth: 420, MinHeight: 440,
		Hidden: !s.visible,
	})
	var ready sync.Once
	s.window.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) {
		ready.Do(func() {
			application.InvokeAsync(func() {
				configureScrolling(s.window)
				close(s.windowReady)
			})
		})
	})
	s.window.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		if s.host.Load() {
			event.Cancel()
			application.InvokeAsync(func() {
				s.visible = false
				s.window.Hide()
			})
		}
	})
	app.Event.OnApplicationEvent(events.Linux.SystemThemeChanged, func(*application.ApplicationEvent) {
		app.Event.Emit("grove-theme-changed")
	})
	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		s.ensureTray()
	})
	s.workers.Go(func() {
		s.serveOpenRequests(func() {
			application.InvokeAsync(func() {
				s.completeOpen(func() {
					s.visible = true
					s.window.Show()
					s.window.Focus()
					if s.statusRequested.Swap(false) {
						s.window.ExecJS("window.dispatchEvent(new Event('grove-status'))")
					}
					s.ensureTray()
				})
			})
		})
	})
}

func (s *desktopSession) serveOpenRequests(open func()) {
	select {
	case <-s.ctx.Done():
		return
	case <-s.windowReady:
	}
	for {
		select {
		case <-s.ctx.Done():
			return
		case <-s.openRequests:
			if s.ctx.Err() == nil {
				open()
			}
		}
	}
}

func (s *desktopSession) requestOpen() {
	if s.openPending.CompareAndSwap(false, true) {
		s.openRequests <- struct{}{}
	}
}

func (s *desktopSession) completeOpen(show func()) {
	defer s.openPending.Store(false)
	if s.ctx.Err() == nil {
		show()
	}
}

func (s *desktopSession) ensureTray() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.running || s.ctx.Err() != nil {
		return
	}
	profile, err := s.setup.TrayProfile()
	if err != nil {
		log.Printf("Grove tray: %v", err)
		return
	}
	if profile == "" {
		return
	}
	s.running = true
	trayCtx, cancel := context.WithCancel(s.ctx)
	done := make(chan struct{})
	s.trayCancel = cancel
	s.trayDone = done
	s.workers.Go(func() {
		defer close(done)
		defer cancel()
		err := tray.Run(trayCtx, tray.Options{
			ProfileDir: profile, ServiceInstance: s.setup.Instance(), Name: s.title,
			Control: func(ctx context.Context, a tray.Action) error {
				action := map[tray.Action]string{tray.ActionPause: "pause", tray.ActionResume: "resume", tray.ActionSync: "sync"}[a]
				return s.setup.Change(ctx, desktop.Change{Action: action})
			},
			OpenWindow:  s.requestOpen,
			QuitWindow:  func() { application.InvokeAsync(s.app.Quit) },
			HostChanged: s.host.Store,
		}, tray.Dependencies{})
		s.mu.Lock()
		s.running = false
		s.trayCancel = nil
		s.host.Store(false)
		s.mu.Unlock()
		if err != nil && trayCtx.Err() == nil {
			log.Printf("Grove tray: %v", err)
			application.InvokeAsync(func() {
				if !s.visible && !s.openPending.Load() && s.ctx.Err() == nil {
					s.app.Quit()
				}
			})
		}
	})
}

func (s *desktopSession) stopTray() {
	s.mu.Lock()
	cancel, done := s.trayCancel, s.trayDone
	s.mu.Unlock()
	if cancel != nil {
		cancel()
		<-done
	}
}

func (s *desktopSession) stop() {
	s.mu.Lock()
	s.cancel()
	s.mu.Unlock()
	s.workers.Wait()
}
