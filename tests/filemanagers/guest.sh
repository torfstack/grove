#!/bin/bash
set -euo pipefail
test -f /.dockerenv
test "$(id -u)" = 0
test -r /packages/fixture.test
install -m755 /packages/fixture.test /tmp/fixture.test
dpkg -i /packages/*.deb
# Capture the exact desktop arguments without starting OAuth or a daemon.
mv /usr/bin/grove-desktop /usr/bin/grove-desktop.fixture
cat > /usr/bin/grove-desktop <<'SH'
#!/bin/sh
printf '%s\n' "$@" > /tmp/activated
SH
chmod 755 /usr/bin/grove-desktop
gtk-update-icon-cache -ft /usr/share/icons/hicolor
install -d -o tester -m700 /tmp/session
runuser -u tester -- env HOME=/home/tester XDG_RUNTIME_DIR=/tmp/session GROVE_FILES_GUEST=1 GSK_RENDERER=cairo GTK_A11Y=none QT_QPA_PLATFORM=xcb XDG_CURRENT_DESKTOP=KDE xvfb-run -a -s '-screen 0 1280x850x24' dbus-run-session -- bash /source/session.sh
dpkg -r grove-nautilus grove-dolphin grove-files
test ! -e /usr/lib/grove/grove-files
test ! -e /usr/share/icons/hicolor/scalable/emblems/grove-synced.svg
test ! -e /usr/share/nautilus-python/extensions/grove.py
test -z "$(find /usr/lib -name 'libgrove*.so')"
test -f /home/tester/Files/synced.txt
echo 'Removal PASS'
