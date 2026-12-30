#!/bin/bash
set -euo pipefail
test -f /.dockerenv
test "$(id -u)" = 0
test -r /packages/fixture.test
install -m755 /packages/fixture.test /tmp/fixture.test
dpkg -i /packages/*.deb
bash /source/graphical.sh /source
dpkg -r grove-nautilus grove-dolphin grove-files
test ! -e /usr/lib/grove/grove-files
test ! -e /usr/share/icons/hicolor/scalable/emblems/grove-synced.svg
test ! -e /usr/share/nautilus-python/extensions/grove.py
test -z "$(find /usr/lib -name 'libgrove*.so')"
test -f /home/tester/Files/synced.txt
echo 'Removal PASS'
