#!/bin/bash
set -eu
grep -Fqw 'grove.fixture=1' /proc/cmdline
test "$(cat /etc/hostname)" = grove-guest
test "$(systemd-detect-virt --vm)" = qemu
failure() {
    set +e
    echo "GROVE_GUEST_FAILURE line $1"
    systemctl --failed --no-pager
    journalctl -b -u fixture -u lightdm -n 16 --no-pager
    tail -10 /home/grovefixture/.xsession-errors
    journalctl -b _UID=1000 -n 15 --no-pager
    systemctl --no-block poweroff
}
trap 'failure "$LINENO"' ERR
id=$(cat /proc/sys/kernel/random/boot_id)
phase=$(cat /run/grove-fixture/ready)
echo "GROVE_GUEST boot phase $phase"
as_user() {
    runuser -u grovefixture -- env XDG_RUNTIME_DIR=/run/user/1000 DBUS_SESSION_BUS_ADDRESS=unix:path=/run/user/1000/bus "$@"
}
for _ in {1..100}; do test -s /run/grove-fixture/session && break; sleep 1; done
sid=$(cat /run/grove-fixture/session)
loginctl show-session "$sid" -p Type -p Service -p Active -p Name
test "$(loginctl show-session "$sid" -p Type --value)" = x11
test "$(loginctl show-session "$sid" -p Service --value)" = lightdm-autologin
test "$(loginctl show-session "$sid" -p Active --value)" = yes
test "$(loginctl show-session "$sid" -p Name --value)" = grovefixture
unit=groved@desktop.service
as_user systemctl --user is-enabled "$unit"
for _ in {1..30}; do
    as_user systemctl --user is-active --quiet "$unit" && break
    sleep 1
done
as_user systemctl --user is-active "$unit"
pid=$(as_user systemctl --user show "$unit" -p MainPID --value)
test "$(readlink /proc/$pid/exe)" = /usr/bin/groved
for _ in {1..90}; do
    item=$(as_user busctl --user --no-pager --no-legend list | awk '/^org.grove.Tray.p/ {print $1}')
    test -n "$item" && test -e /run/grove-fixture/registered && break
    sleep 1
done
test -n "$item"
test -e /run/grove-fixture/registered
as_user busctl --user get-property "$item" /StatusNotifierItem org.kde.StatusNotifierItem Status
echo "GROVE_GUEST watcher received tray registration"
tray=$(pgrep -u 1000 -x grove-desktop)
test "$(readlink /proc/$tray/exe)" = /usr/bin/grove-desktop
echo "GROVE_GUEST graphical login, enabled daemon and tray confirmed"
base=/home/grovefixture/run
for _ in {1..30}; do
    test "$(cat "$base/local/a")" = "revision $phase" && break
    sleep 1
done
test "$(cat "$base/local/a")" = "revision $phase"
status=$base/profile/daemon-status.json
completed() {
    python3 -c 'import json,sys; d=json.load(open(sys.argv[1])); assert d["outcome"]=="completed" and d["phase"]=="waiting"; print(d["attempt_finished_at"])' "$status"
}
kill -TERM "$tray"
for _ in {1..30}; do test ! -e /proc/$tray && break; sleep 1; done
test ! -e /proc/$tray
for _ in {1..30}; do
    before=$(completed 2>/dev/null) && break
    sleep 1
done
test -n "$before"
for _ in {1..30}; do
    after=$(completed 2>/dev/null) && test "$before" != "$after" && break
    sleep 1
done
test -n "$after" && test "$after" != "$before"
test "$(as_user systemctl --user show "$unit" -p MainPID --value)" = "$pid"
echo "GROVE_GUEST revision $phase verified, same daemon completed another sync without desktop"
if [ "$phase" = 2 ]; then
    echo "$id" > /var/lib/grove-boot-id
    echo GROVE_GUEST_REBOOT
    systemctl --no-block reboot
else
    test "$phase" = 3
    test "$id" != "$(cat /var/lib/grove-boot-id)"
    echo GROVE_GUEST_PASS
    systemctl --no-block poweroff
fi
