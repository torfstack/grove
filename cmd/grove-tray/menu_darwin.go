package main

import (
	"context"

	"fyne.io/systray"
	"github.com/torfstack/grove/internal/tray"
)

func openMenu(ctx context.Context, opts tray.Options) (tray.TrayBus, error) {
	return tray.OpenNativeBus(ctx, opts, systrayMenu{})
}

type systrayMenu struct{}

func (systrayMenu) ResetMenu() { systray.ResetMenu() }
func (systrayMenu) AddMenuItem(label, tip string) tray.NativeMenuItem {
	return systrayMenuItem{systray.AddMenuItem(label, tip)}
}
func (systrayMenu) AddSeparator()               { systray.AddSeparator() }
func (systrayMenu) SetTemplateIcon(b, _ []byte) { systray.SetTemplateIcon(b, b) }
func (systrayMenu) SetTooltip(v string)         { systray.SetTooltip(v) }
func (systrayMenu) Quit()                       { systray.Quit() }

type systrayMenuItem struct{ item *systray.MenuItem }

func (i systrayMenuItem) Disable()                 { i.item.Disable() }
func (i systrayMenuItem) Clicked() <-chan struct{} { return i.item.ClickedCh }
