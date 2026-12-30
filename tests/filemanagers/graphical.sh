#!/bin/bash
set -euo pipefail
test -f /.dockerenv
test "$(id -u)" = 0
test -x /tmp/fixture.test
# Capture the exact desktop arguments without starting OAuth or a daemon.
mv /usr/bin/grove-desktop /usr/bin/grove-desktop.fixture
cat > /usr/bin/grove-desktop <<'SH'
#!/bin/sh
printf '%s\n' "$@" > /tmp/activated
SH
chmod 755 /usr/bin/grove-desktop
gtk-update-icon-cache -ft /usr/share/icons/hicolor
install -d -o tester -m700 /tmp/session
runuser -u tester -- env HOME=/home/tester XDG_RUNTIME_DIR=/tmp/session GROVE_FILES_GUEST=1 GSK_RENDERER=cairo GTK_A11Y=none QT_QPA_PLATFORM=xcb XDG_CURRENT_DESKTOP=KDE xvfb-run -a -s '-screen 0 1280x850x24' dbus-run-session -- bash "${1:?fixture scripts}/session.sh"
mv /usr/bin/grove-desktop.fixture /usr/bin/grove-desktop
