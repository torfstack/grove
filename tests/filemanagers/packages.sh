#!/bin/bash
set -euo pipefail
build='sh contrib/linux/package.sh "$FORMAT" 0.0.1 && bash contrib/filemanagers/package.sh 0.0.1'
addons=(grove-nautilus grove-dolphin grove-files)
case "$1" in
    ubuntu)
        bash -ec "$build"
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
for plugin in "$plugins/overlayicon/libgroveoverlay.so" "$plugins/kfileitemaction/libgroveactions.so"; do
    test -s "$plugin"
    deps=$(ldd "$plugin")
    [[ $deps != *"not found"* ]]
done
"${remove[@]}" "${addons[@]}"
test -x /usr/bin/grove-desktop
test ! -e /usr/lib/grove/grove-files
test ! -e /usr/share/nautilus-python/extensions/grove.py
test ! -e "$plugins/overlayicon/libgroveoverlay.so"
test ! -e "$plugins/kfileitemaction/libgroveactions.so"
