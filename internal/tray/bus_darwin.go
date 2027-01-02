//go:build darwin

package tray

import (
	"context"
	"errors"
	"slices"
	"sync"

	"github.com/torfstack/grove/internal/privatefs"
)

type NativeMenu interface {
	ResetMenu()
	AddMenuItem(string, string) NativeMenuItem
	AddSeparator()
	SetTemplateIcon([]byte, []byte)
	SetTooltip(string)
	Quit()
}

type NativeMenuItem interface {
	Disable()
	Clicked() <-chan struct{}
}

type nativeBus struct {
	menu       NativeMenu
	actions    chan Action
	done       chan struct{}
	cancel     context.CancelFunc
	once       sync.Once
	mu         sync.Mutex
	actionMu   sync.Mutex
	lock       *privatefs.Lock
	itemCancel context.CancelFunc
	rows       []Row
}

func defaultBus(context.Context, Options) (TrayBus, error) {
	return nil, errors.New("native menu required")
}

func OpenNativeBus(ctx context.Context, opts Options, menu NativeMenu) (TrayBus, error) {
	lock, err := acquireTrayLease(opts.ProfileDir)
	if err != nil {
		return nil, errors.New("tray already running or identity lock unavailable")
	}
	life, cancel := context.WithCancel(ctx)
	b := &nativeBus{menu: menu, actions: make(chan Action, 8), done: make(chan struct{}), cancel: cancel, lock: lock}
	go func() { <-life.Done(); close(b.done) }()
	return b, nil
}

func (b *nativeBus) Actions() <-chan Action { return b.actions }
func (b *nativeBus) Done() <-chan struct{}  { return b.done }
func (b *nativeBus) Close() error {
	var err error
	b.once.Do(func() {
		b.cancel()
		b.mu.Lock()
		if b.itemCancel != nil {
			b.itemCancel()
			b.itemCancel = nil
		}
		b.mu.Unlock()
		b.menu.Quit()
		if b.lock != nil {
			err = b.lock.Close()
		}
	})
	return err
}

func (b *nativeBus) Publish(view View) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(view.Rows) == 0 {
		return errors.New("empty tray menu")
	}
	if !slices.Equal(b.rows, view.Rows) {
		if b.itemCancel != nil {
			b.itemCancel()
		}
		itemCtx, itemCancel := context.WithCancel(context.Background())
		b.itemCancel = itemCancel
		b.menu.ResetMenu()
		for _, row := range view.Rows {
			if row.Separator {
				b.menu.AddSeparator()
				continue
			}
			item := b.menu.AddMenuItem(row.Label, "")
			if !row.Enabled {
				item.Disable()
			}
			go b.forwardClicks(itemCtx, item, row.Action)
		}
		b.rows = append([]Row(nil), view.Rows...)
	}
	icon := iconFor(view.IconName)
	if len(icon) == 0 {
		return errors.New("tray icon unavailable")
	}
	b.menu.SetTemplateIcon(icon, icon)
	b.menu.SetTooltip(view.TooltipTitle + ": " + view.TooltipText)
	return nil
}

func (b *nativeBus) forwardClicks(itemCtx context.Context, item NativeMenuItem, action Action) {
	for {
		select {
		case _, ok := <-item.Clicked():
			if !ok {
				return
			}
			enqueueAction(b.actions, &b.actionMu, action)
		case <-itemCtx.Done():
			return
		case <-b.done:
			return
		}
	}
}
