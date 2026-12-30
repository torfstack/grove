#!/bin/sh
set -eu
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
go test -c -o "$work/auth.test" ./internal/auth
go test -c -o "$work/daemon.test" ./cmd/groved
go test -c -o "$work/desktop.test" ./internal/desktop
export HOME="$work" XDG_RUNTIME_DIR="$work/run" XDG_CONFIG_HOME="$work/config" XDG_DATA_HOME="$work/data" XDG_CACHE_HOME="$work/cache"
mkdir -m 700 "$XDG_RUNTIME_DIR"
export TMPDIR="$work"
cd "$work"
unset GNOME_KEYRING_CONTROL DBUS_SESSION_BUS_ADDRESS DISPLAY WAYLAND_DISPLAY
dbus-run-session -- sh -ec '
  export GNOME_KEYRING_CONTROL="$XDG_RUNTIME_DIR/keyring"
  printf "%s" fixture | gnome-keyring-daemon --unlock --components=secrets >/dev/null
  export GROVE_ISOLATED_VAULT=1
  "$HOME/desktop.test" -test.v -test.run "^(TestAccountSwitch|TestReauthorize|TestCompleteInterruptedDisconnect)$" -test.timeout 60s
  "$HOME/daemon.test" -test.v -test.run "^TestGrovedProcessOwnershipAndSignals$" -test.timeout 90s
  GROVE_TEST_GNOME=1 "$HOME/auth.test" -test.v -test.run "^TestNative" -test.timeout 45s
'
