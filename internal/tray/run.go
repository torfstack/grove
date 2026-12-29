package tray

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/torfstack/grove/internal/daemon"
	"github.com/torfstack/grove/internal/syncengine"
)

type TrayBus interface {
	Publish(View) error
	Actions() <-chan Action
	Done() <-chan struct{}
	Close() error
}
type Controller interface {
	Observe(context.Context) (ServiceState, error)
	Request(context.Context, Action, Sample) error
	Close() error
}
type Dependencies struct {
	Inspect     func(context.Context, string) (daemon.StatusReport, error)
	Clock       daemon.TimerClock
	OpenBus     func(context.Context, Options) (TrayBus, error)
	OpenService func(context.Context, Options) (Controller, error)
}
type Failure struct {
	reason string
	cause  error
}

func (e *Failure) Error() string                  { return "tray failed: " + e.reason }
func (e *Failure) Unwrap() error                  { return e.cause }
func trayFailed(reason string, cause error) error { return &Failure{reason, cause} }
func Run(ctx context.Context, opts Options, deps Dependencies) (err error) {
	if ctx.Err() != nil {
		return nil
	}
	opts, err = NormalizeOptions(opts)
	if err != nil {
		return trayFailed("invalid profile or tray configuration", err)
	}
	if deps.Inspect == nil {
		deps.Inspect = func(ctx context.Context, path string) (daemon.StatusReport, error) {
			return daemon.Inspect(ctx, path, syncengine.Service{})
		}
	}
	if deps.Clock == nil {
		deps.Clock = trayClock{}
	}
	if deps.OpenBus == nil {
		deps.OpenBus = func(ctx context.Context, o Options) (TrayBus, error) { return OpenBus(ctx, o) }
	}
	if deps.OpenService == nil {
		deps.OpenService = func(ctx context.Context, o Options) (Controller, error) {
			return OpenService(ctx, o)
		}
	}
	life, cancel := context.WithCancel(ctx)
	defer cancel()
	report, inspectErr := deps.Inspect(life, opts.ProfileDir)
	if ctx.Err() != nil {
		return nil
	}
	if inspectErr != nil {
		return trayFailed("profile unavailable", inspectErr)
	}
	bus, err := deps.OpenBus(life, opts)
	if err != nil {
		return trayFailed("session bus unavailable or tray already running", err)
	}
	r := &trayLoop{bus: bus, opts: opts, deps: deps, current: Sample{Status: report},
		requests: make(chan struct{}, 1), observed: make(chan observation, 1), controlDone: make(chan error, 1)}
	defer func() {
		cancel()
		if r.timer != nil {
			r.timer.Stop()
		}
		r.workers.Wait()
		if r.controller != nil {
			if closeErr := r.controller.Close(); closeErr != nil {
				err = errors.Join(err, trayFailed("service cleanup failed", closeErr))
			}
		}
		if closeErr := bus.Close(); closeErr != nil {
			err = errors.Join(err, trayFailed("bus cleanup failed", closeErr))
		}
	}()
	err = r.run(life)
	// Canceling the tray also closes its D-Bus connection during in-flight publications.
	if ctx.Err() != nil {
		return nil
	}
	return err
}

func (r *trayLoop) run(ctx context.Context) error {
	r.openService(ctx)
	if ctx.Err() != nil {
		return nil
	}
	if err := r.publish(); err != nil {
		return err
	}
	r.workers.Add(1)
	go r.inspect(ctx)
	r.resetTimer()
	return r.loop(ctx)
}

type observation struct {
	sample  Sample
	service ServiceState
}

type trayLoop struct {
	bus           TrayBus
	opts          Options
	deps          Dependencies
	controller    Controller
	workers       sync.WaitGroup
	timer         daemon.Timer
	current       Sample
	memory        Memory
	view          View
	service       ServiceState
	pending       Action
	controlActive bool
	controlError  string
	requests      chan struct{}
	observed      chan observation
	controlDone   chan error
}

func (r *trayLoop) openService(ctx context.Context) {
	if r.opts.ServiceInstance == "" {
		return
	}
	controller, err := r.deps.OpenService(ctx, r.opts)
	if err != nil {
		r.service = ServiceState{Unit: "groved@" + r.opts.ServiceInstance + ".service", Phase: "unavailable", Reason: "service monitoring unavailable"}
		return
	}
	r.controller = controller
	r.service, _ = controller.Observe(ctx)
}

func (r *trayLoop) publish() error {
	display := r.service
	if r.controlActive {
		display.CanStart = false
		display.CanStop = false
	}
	if r.controlError != "" {
		display.Reason = r.controlError
	}
	r.memory, r.view = Reduce(r.memory, r.current, display, r.opts)
	if err := r.bus.Publish(r.view); err != nil {
		return trayFailed("status publication failed", err)
	}
	return nil
}

func (r *trayLoop) requestRefresh() {
	select {
	case r.requests <- struct{}{}:
	default:
	}
}

func (r *trayLoop) inspect(ctx context.Context) {
	defer r.workers.Done()
	for {
		select {
		case <-ctx.Done():
			return
		case <-r.requests:
			report, err := r.deps.Inspect(ctx, r.opts.ProfileDir)
			result := observation{sample: Sample{Status: report, Err: err}}
			if r.controller != nil {
				result.service, _ = r.controller.Observe(ctx)
			}
			select {
			case r.observed <- result:
			case <-ctx.Done():
				return
			}
		}
	}
}

func (r *trayLoop) resetTimer() {
	if r.timer != nil {
		r.timer.Stop()
	}
	r.timer = r.deps.Clock.NewTimer(2 * time.Second)
}

func (r *trayLoop) enabled(action Action) bool {
	for _, row := range r.view.Rows {
		if row.Action == action && row.Enabled {
			return true
		}
	}
	return false
}

func (r *trayLoop) loop(ctx context.Context) error {
	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
			return nil
		case <-r.bus.Done():
			if ctx.Err() != nil {
				return nil
			}
			return trayFailed("session bus disconnected", nil)
		case <-r.timer.C():
			r.requestRefresh()
		case action := <-r.bus.Actions():
			if action == ActionQuit {
				if r.opts.QuitWindow != nil {
					r.opts.QuitWindow()
				}
				return nil
			}
			r.handleAction(ctx, action)
		case result := <-r.observed:
			if ctx.Err() != nil {
				return nil
			}
			if err := r.applyObservation(ctx, result); err != nil {
				return err
			}
		case controlErr := <-r.controlDone:
			if ctx.Err() != nil {
				return nil
			}
			if err := r.finishControl(controlErr); err != nil {
				return err
			}
		}
	}
	return nil
}

func (r *trayLoop) finishControl(controlErr error) error {
	r.controlActive = false
	if controlErr != nil {
		r.controlError = "service action failed or outcome unknown"
	}
	if err := r.publish(); err != nil {
		return err
	}
	r.requestRefresh()
	return nil
}

func (r *trayLoop) handleAction(ctx context.Context, action Action) {
	switch action {
	case ActionOpen:
		if r.opts.OpenWindow != nil {
			r.opts.OpenWindow()
		}
	case ActionRefresh:
		r.requestRefresh()
	case ActionPause, ActionResume, ActionSync:
		if !r.controlActive && r.pending == ActionNone && r.opts.Control != nil && r.enabled(action) {
			r.controlActive = true
			r.controlError = ""
			r.runControl(ctx, func() error { return r.opts.Control(ctx, action) })
		}
	case ActionStart, ActionStop:
		if !r.controlActive && r.pending == ActionNone && r.controller != nil && r.enabled(action) {
			r.pending = action
			r.requestRefresh()
		}
	}
}

func (r *trayLoop) applyObservation(ctx context.Context, result observation) error {
	r.current = result.sample
	if r.controller != nil {
		r.service = result.service
	}
	r.resetTimer()
	if err := r.publish(); err != nil {
		return err
	}
	action := r.pending
	r.pending = ActionNone
	if action == ActionNone || !r.enabled(action) || r.controlActive {
		return nil
	}
	r.controlActive = true
	r.controlError = ""
	r.service.CanStart = false
	r.service.CanStop = false
	r.service.Phase = "starting"
	if action == ActionStop {
		r.service.Phase = "stopping"
	}
	if err := r.publish(); err != nil {
		return err
	}
	snapshot := r.current
	r.runControl(ctx, func() error { return r.controller.Request(ctx, action, snapshot) })
	return nil
}

func (r *trayLoop) runControl(ctx context.Context, run func() error) {
	r.workers.Add(1)
	go func() {
		defer r.workers.Done()
		err := run()
		select {
		case r.controlDone <- err:
		case <-ctx.Done():
		}
	}()
}

type trayClock struct{}
type trayTimer struct{ timer *time.Timer }

func (trayClock) Now() time.Time { return time.Now() }
func (trayClock) Wait(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
func (trayClock) NewTimer(d time.Duration) daemon.Timer { return trayTimer{time.NewTimer(d)} }
func (t trayTimer) C() <-chan time.Time                 { return t.timer.C }
func (t trayTimer) Stop() bool                          { return t.timer.Stop() }
