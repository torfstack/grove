#!/bin/bash
set -euo pipefail
test -f /.dockerenv
test "$PWD" = /src
test "$(id -u)" = 0
qt=Qt6Core
build="sh contrib/linux/package.sh $FORMAT 0.0.1 && bash contrib/filemanagers/package.sh 0.0.1"
addons=(grove-nautilus grove-dolphin grove-files)
case "$1" in
    ubuntu)
        bash -ec "$build"
        qt=Qt5Core
        dpkg -i dist/*.deb
        plugins=/usr/lib/x86_64-linux-gnu/qt5/plugins/kf5
        remove=(dpkg -r)
        ;;
    fedora)
        bash -ec "$build"
        dnf install -y dist/*.rpm
        plugins=/usr/lib64/qt6/plugins/kf6
        remove=(rpm -e)
        ;;
    arch)
        chown -R builder /src
        runuser -u builder -- env PATH="$PATH" FORMAT=arch bash -ec "$build"
        pacman --noconfirm -U dist/*.pkg.tar.zst
        plugins=/usr/lib/qt6/plugins/kf6
        remove=(pacman --noconfirm -R)
        ;;
esac
test -x /usr/lib/grove/grove-files
test -s /usr/share/nautilus-python/extensions/grove.py
PYTHONPATH=/usr/share/nautilus-python/extensions python3 -B -c 'import grove; grove.Grove()'
# pkg-config supplies separate compiler and linker arguments in the distro fixture.
# shellcheck disable=SC2046
g++ -std=c++17 -fPIC tests/filemanagers/load.cpp -o /tmp/load $(pkg-config --cflags --libs "$qt")
/tmp/load "$plugins/overlayicon/libgroveoverlay.so" "$plugins/kfileitemaction/libgroveactions.so"
test -s /usr/share/icons/hicolor/scalable/emblems/grove-synced.svg
go test -c -o /tmp/fixture.test ./internal/syncengine
useradd -m tester
timeout 150 bash tests/filemanagers/graphical.sh /src/tests/filemanagers
test -f /home/tester/Files/synced.txt
"${remove[@]}" "${addons[@]}"
test -x /usr/bin/grove-desktop
test ! -e /usr/lib/grove/grove-files
test ! -e /usr/share/nautilus-python/extensions/grove.py
test ! -e "$plugins/overlayicon/libgroveoverlay.so"
test ! -e "$plugins/kfileitemaction/libgroveactions.so"
