#!/bin/bash
set -euo pipefail
test "$(cat /etc/hostname)" = grove-wayland
test "$(systemd-detect-virt --vm)" = qemu
test "$HOME" = /home/grovefixture
umask 077
export LANG=C.UTF-8 XDG_SESSION_TYPE=wayland WAYLAND_DISPLAY=wayland-0
export GDK_BACKEND=wayland GTK_A11Y=none QT_QPA_PLATFORM=wayland
export XDG_CURRENT_DESKTOP=$1
cd "$HOME"
trap 'echo "failed at $LINENO"; tail -40 /tmp/shell.log; grep -E "ERROR|bwrap|[Ss]andbox|SIGABRT|[Ff]ailed" /tmp/window.log | head 2>/dev/null || true' ERR
wait_for() {
    for _ in {1..240}; do if "$@" >/dev/null 2>&1; then return; fi; sleep .2; done
    return 1
}
if [[ $1 == GNOME ]]; then
    gnome-shell --wayland --no-x11 --headless --virtual-monitor 1280x800 --wayland-display wayland-0 >/tmp/shell.log 2>&1 &
else
    dbus-run-session -- gnome-shell --wayland --no-x11 --headless --virtual-monitor 1440x900 --wayland-display outer >/tmp/outer.log 2>&1 &
    wait_for env WAYLAND_DISPLAY=outer wayland-info
    # The virtual compositor runs without the system binary's scheduling capability.
    cp /usr/bin/kwin_wayland /tmp/kwin_wayland
    KWIN_COMPOSE=Q /tmp/kwin_wayland --wayland-display outer --width 1280 --height 800 --socket wayland-0 >/tmp/shell.log 2>&1 &
fi
wait_for wayland-info
dbus-update-activation-environment WAYLAND_DISPLAY XDG_CURRENT_DESKTOP XDG_SESSION_TYPE QT_QPA_PLATFORM
echo "$1 Wayland ready"
if [[ $1 == KDE ]]; then
    export KDE_FULL_SESSION=true KDE_SESSION_VERSION=6
    dbus-update-activation-environment KDE_FULL_SESSION KDE_SESSION_VERSION
    kded6 >>/tmp/shell.log 2>&1 &
    wait_for busctl --user get-property org.kde.StatusNotifierWatcher /StatusNotifierWatcher org.kde.StatusNotifierWatcher RegisteredStatusNotifierItems
    QT_QUICK_BACKEND=software plasmashell >>/tmp/shell.log 2>&1 &
    wait_for busctl --user call org.freedesktop.Notifications /org/freedesktop/Notifications org.freedesktop.Notifications GetCapabilities
fi
GROVE_GUEST_TEST=1 /fixture/drive.test -test.run=^TestBootDrive$ -test.timeout=0 &
wait_for test -f /run/grove-fixture/ready
mkdir -p .config/grove/desktop
base=$HOME/run
echo "{\"Version\":2,\"Prepared\":true,\"Complete\":true,\"ProfileDir\":\"$base/profile\",\"RegistryDir\":\"$base/registry\",\"Request\":{\"RootID\":\"root\",\"Destination\":\"$base/local\"}}" > .config/grove/desktop/setup.json
echo "{\"version\":1,\"profile_dir\":\"$base/profile\",\"registry_dir\":\"$base/registry\",\"desktop\":true,\"mode\":\"download\",\"interval\":\"1s\"}" > desktop.json
/fixture/groved --config "$HOME/desktop.json" &
daemon=$!
wait_for grep -q 'revision 2' run/local/a
WAYLAND_DEBUG=client /fixture/grove-desktop >/tmp/window.log 2>&1 &
window=$!
wait_for grep -q 'xdg_toplevel.*set_title.*Grove' /tmp/window.log
wait_for grep -Fq 'set_app_id("org.grove.Desktop")' /tmp/window.log
timeout 30 /fixture/grove-desktop --status >/tmp/second.log 2>&1
if grep -Fq "failed to notify first instance" /tmp/second.log; then exit 1; fi
kill -0 "$window"
echo "$1 opened and reused window"
tray_item() {
    busctl --user list --no-legend | awk '/^org.grove.Tray.p/ {print $1}'
}
test -n "$(tray_item)"
registered() {
    local owner
    owner=$(busctl --user call org.freedesktop.DBus /org/freedesktop/DBus org.freedesktop.DBus GetNameOwner s "$(tray_item)" | cut -d '"' -f2)
    test -n "$owner" && busctl --user get-property org.kde.StatusNotifierWatcher /StatusNotifierWatcher org.kde.StatusNotifierWatcher RegisteredStatusNotifierItems | grep -Fq "$owner/StatusNotifierItem"
}
if [[ $1 == KDE ]]; then
    wait_for registered
    echo "Plasma registered Grove"
else
    if busctl --user list | grep -Fq org.kde.StatusNotifierWatcher; then exit 1; fi
    wait_for grep -q "waiting for a tray host" /tmp/window.log
    echo "GNOME window available without a tray host"
fi
GROVE_GUEST_TEST=1 /fixture/drive.test -test.run=^TestWaylandGuestNotice$ -test.v | tee /tmp/notice.log | grep -F -- "--- PASS: TestWaylandGuestNotice"
kill -TERM "$window"
wait "$window" || true
finished() {
    python3 -c 'import json; d=json.load(open("run/profile/daemon-status.json")); assert d["outcome"]=="completed" and d["phase"]=="waiting"; assert d["attempt_finished_at"]; print(d["attempt_finished_at"])'
}
capture_finished() { before=$(finished); }
wait_for capture_finished
sleep 6
kill -0 "$daemon"
advanced() { local now; now=$(finished) && test "$before" != "$now"; }
wait_for advanced
echo "$1 independent daemon PASS"
