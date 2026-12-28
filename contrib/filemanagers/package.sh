#!/bin/bash
set -euo pipefail
version=${1:?pass Grove version}
[[ $version =~ ^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]
arch=$(dpkg --print-architecture)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
src=contrib/filemanagers
out=$PWD/dist
mkdir -p "$out" "$work/debian"
printf 'Source: grove\n' > "$work/debian/control"
package() {
    local name=$1 depends=$2
    mkdir -p "$work/$name/DEBIAN"
    cat > "$work/$name/DEBIAN/control" <<CONTROL
Package: grove-$name
Version: $version-1
Architecture: $arch
Maintainer: Grove <grove@localhost>
Depends: $depends
Description: Grove file manager integration ($name)
CONTROL
    dpkg-deb --root-owner-group --build "$work/$name" "$out/"
}
go build -trimpath -o "$work/files/usr/lib/grove/grove-files" ./cmd/grove-files
install -Dm644 "$src"/icons/*.svg -t "$work/files/usr/share/icons/hicolor/scalable/emblems"
package files "grove (= $version-1)"
install -Dm644 "$src/grove.py" "$work/nautilus/usr/share/nautilus-python/extensions/grove.py"
package nautilus "grove-files (= $version-1), python3-nautilus (>= 4), nautilus (>= 43), librsvg2-common"
cmake -S "$src" -B "$work/build" -DCMAKE_INSTALL_PREFIX=/usr -DKDE_INSTALL_PLUGINDIR="lib/$(dpkg-architecture -qDEB_HOST_MULTIARCH)/qt6/plugins" -DCMAKE_BUILD_TYPE=Release
cmake --build "$work/build" -j2
DESTDIR="$work/dolphin" cmake --install "$work/build"
deps=$(cd "$work" && dpkg-shlibdeps -O dolphin/usr/lib/*/qt6/plugins/kf6/{overlayicon,kfileitemaction}/*.so)
package dolphin "grove-files (= $version-1), dolphin (>= 4:24.02), qt6-svg-plugins, ${deps#shlibs:Depends=}"
