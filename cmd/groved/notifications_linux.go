package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/torfstack/grove/internal/daemon"
)

const notifyService = "org.freedesktop.Notifications"
const notifyPath dbus.ObjectPath = "/org/freedesktop/Notifications"

func notificationSink(ctx context.Context, path string) func(daemon.Problems) {
	updates := make(chan daemon.Problems, 1)
	account := "1"
	if filepath.Base(path) == "desktop2.json" {
		account = "2"
	}
	go serveNotifications(ctx, updates, account)
	return func(p daemon.Problems) {
		select {
		case <-updates:
		default:
		}
		select {
		case updates <- p:
		default:
		}
	}
}

func openStatus(ctx context.Context, account string) {
	binary, err := os.Executable()
	if err != nil {
		return
	}
	desktop := filepath.Join(filepath.Dir(binary), "grove-desktop")
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	// Keep the window outside the daemon's systemd control group.
	_ = exec.CommandContext(ctx, "systemd-run", "--user", "--quiet", "--collect", "--", desktop, "--status", "--account", account).Run()
}

type notice struct {
	generation uint64
	id         uint32
}

type notifications struct {
	account            string
	conn               *dbus.Conn
	signals            chan *dbus.Signal
	owner              string
	actions            bool
	failure, conflicts notice
}

func serveNotifications(ctx context.Context, updates <-chan daemon.Problems, account string) {
	var n notifications
	defer n.disconnect()
	for {
		select {
		case <-ctx.Done():
			return
		case p := <-updates:
			if ctx.Err() != nil {
				return
			}
			n.account = account
			n.update(ctx, p)
		case signal, ok := <-n.signals:
			if !ok {
				n.disconnect()
				continue
			}
			if n.activate(ctx, signal) {
				openStatus(ctx, account)
			}
		}
	}
}

func (n *notifications) disconnect() {
	if n.conn != nil {
		_ = n.conn.Close()
	}
	*n = notifications{account: n.account}
}

func (n *notifications) connect(ctx context.Context) bool {
	if n.conn != nil && n.conn.Connected() {
		return true
	}
	n.disconnect()
	conn, err := dbus.SessionBusPrivateNoAutoStartup(dbus.WithContext(ctx))
	if err != nil {
		return false
	}
	n.conn = conn
	if conn.Auth(nil) != nil || conn.Hello() != nil {
		n.disconnect()
		return false
	}
	n.signals = make(chan *dbus.Signal, 8)
	conn.Signal(n.signals)
	match, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	n.actions = conn.AddMatchSignalContext(match, dbus.WithMatchSender(notifyService), dbus.WithMatchObjectPath(notifyPath), dbus.WithMatchInterface(notifyService)) == nil
	return true
}

func (n *notifications) server(ctx context.Context) string {
	var owner string
	if n.conn.BusObject().CallWithContext(ctx, "org.freedesktop.DBus.GetNameOwner", 0, notifyService).Store(&owner) != nil {
		return ""
	}
	return owner
}

func (n *notifications) update(parent context.Context, p daemon.Problems) {
	if p.Failure == 0 && p.Conflicts == 0 && n.failure.id == 0 && n.conflicts.id == 0 {
		n.failure, n.conflicts = notice{}, notice{}
		return
	}
	if !n.connect(parent) {
		return
	}
	ctx, cancel := context.WithTimeout(parent, 3*time.Second)
	defer cancel()
	owner := n.server(ctx)
	if owner == "" {
		if p.Failure == 0 && p.Conflicts == 0 {
			return
		}
		// Some desktops activate the notification service on its first call.
		if n.conn.Object(notifyService, notifyPath).CallWithContext(ctx, notifyService+".GetCapabilities", 0).Err != nil {
			return
		}
		owner = n.server(ctx)
		if owner == "" {
			return
		}
	}
	if owner != n.owner {
		n.owner = owner
		n.failure, n.conflicts = notice{}, notice{}
	}
	title, body := "Grove sync failed", "Open Grove to check sync status and recovery."
	if p.Authorization {
		title, body = "Grove needs Google Drive access", "Check your Google authorization in Grove."
	}
	n.send(ctx, &n.failure, p.Failure, title, body)
	n.send(ctx, &n.conflicts, p.Conflicts, "Grove found conflicting changes", "Open Grove to review unresolved conflicts.")
}

func (n *notifications) send(ctx context.Context, last *notice, generation uint64, title, body string) {
	if generation == last.generation {
		return
	}
	obj := n.conn.Object(n.owner, notifyPath)
	if generation == 0 {
		if last.id != 0 {
			_ = obj.CallWithContext(ctx, notifyService+".CloseNotification", 0, last.id)
		}
		*last = notice{}
		return
	}
	if n.account != "" {
		title += " · Account " + n.account
	}
	var actions []string
	if n.actions {
		var caps []string
		if obj.CallWithContext(ctx, notifyService+".GetCapabilities", 0).Store(&caps) == nil && slices.Contains(caps, "actions") {
			actions = []string{"default", "Open Grove", "open", "Open Grove"}
		}
	}
	var id uint32
	if obj.CallWithContext(ctx, notifyService+".Notify", 0, "Grove", last.id, "", title, body, actions, map[string]dbus.Variant{}, int32(-1)).Store(&id) == nil && id != 0 {
		*last = notice{generation: generation, id: id}
	}
}

func (n *notifications) activate(parent context.Context, s *dbus.Signal) bool {
	if s == nil || s.Sender != n.owner || s.Path != notifyPath || len(s.Body) != 2 {
		return false
	}
	id, ok := s.Body[0].(uint32)
	if !ok || id == 0 {
		return false
	}
	for _, item := range []*notice{&n.failure, &n.conflicts} {
		if item.id != id {
			continue
		}
		if s.Name == notifyService+".NotificationClosed" {
			item.id = 0
			return false
		}
		action, ok := s.Body[1].(string)
		if s.Name != notifyService+".ActionInvoked" || !ok || (action != "default" && action != "open") {
			return false
		}
		ctx, cancel := context.WithTimeout(parent, time.Second)
		defer cancel()
		if n.server(ctx) != n.owner {
			return false
		}
		item.id = 0
		return true
	}
	return false
}
