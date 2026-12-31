#!/bin/bash
set -eu
grep -Fqw 'grove.fixture=1' /proc/cmdline
test "$(cat /etc/hostname)" = grove-guest
test "$(systemd-detect-virt --vm)" = qemu
failure() {
    echo "GROVE_PACKAGE_FAIL line $1"
    python3 -c 'import json; d=json.load(open(".local/state/grove/profiles/desktop/daemon-status.json")); print(d.get("phase"), d.get("outcome"), d.get("reason"))' || true
    systemctl --no-block poweroff
}
trap 'failure "$LINENO"' ERR
cd /home/grovefixture
wait_for() {
    for _ in {1..100}; do
        if "$@" 2>/dev/null; then return; fi
        sleep 1
    done
    return 1
}
interval() {
    python3 -c 'import json,sys; assert json.load(open(".config/grove/daemons/desktop.json"))["interval"] == sys.argv[1]' "$1"
}
as_user() {
    runuser -u grovefixture -- env XDG_RUNTIME_DIR=/run/user/1000 DBUS_SESSION_BUS_ADDRESS=unix:path=/run/user/1000/bus DISPLAY=:0 XAUTHORITY=/home/grovefixture/.Xauthority "$@"
}
wait_for interval 5s
test "$(cat local/chosen/doc)" = first
test ! -e local/excluded
echo GROVE_PACKAGE_SELECTED
as_user sh -c 'printf upload >local/chosen/added'
wait_for test -s received
sleep 2
test "$(cat received)" = upload
python3 -c 'import json; d=json.load(open("uploaded")); assert d["parents"]==["chosen"] and d["name"]=="added"'
echo GROVE_PACKAGE_UPLOAD
as_user systemctl --user stop groved@desktop.service
as_user sh -c 'printf local >local/chosen/doc; printf second >remote'
as_user systemctl --user start groved@desktop.service
resolved() { test "$(cat local/chosen/doc)" = second; }
# Only the first window changes the interval after confirming a conflict.
wait_for interval 15s
wait_for resolved
echo GROVE_PACKAGE_RESOLVED
kill -TERM "$(pgrep -u 1000 -x grove-desktop)"
gone() { ! pgrep -u 1000 -x grove-desktop >/dev/null; }
wait_for gone
as_user systemctl --user restart groved@desktop.service
as_user grove-desktop &
wait_for interval 30s
test ! -e local/excluded
resolved
test "$(cat local/chosen/added)" = upload
kill -TERM "$(pgrep -u 1000 -x grove-desktop)"
wait_for gone
as_user grove-desktop &
reset_complete() {
    python3 -c 'import json; d=json.load(open(".config/grove/desktop/setup.json")); assert d["Version"]==0 and d["Generation"] and not d["Disconnecting"]'
}
wait_for reset_complete
test ! -e .config/grove/desktop/token.json
test ! -e .config/grove/daemons/desktop.json
test ! -e .config/systemd/user/groved@desktop.service
test ! -e .local/state/grove/profiles/desktop/activity.json
test ! -e .local/state/grove/profiles/desktop/daemon-status.json
python3 -c 'import json; assert not json.load(open(".local/state/grove/destinations/registry.json"))["entries"]'
test -s client.json
resolved
test "$(cat local/chosen/added)" = upload
echo GROVE_PACKAGE_RESET
echo GROVE_PACKAGE_PASS
systemctl --no-block poweroff
