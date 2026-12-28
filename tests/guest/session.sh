#!/bin/bash
set -eu
xdpyinfo >/dev/null
echo "$XDG_SESSION_ID" > /run/grove-fixture/session
GROVE_GUEST_TEST=1 /usr/bin/watcher.test -test.run=^TestGuestWatcher$ -test.timeout=0 &
dex -a -e OPENBOX
exec openbox
