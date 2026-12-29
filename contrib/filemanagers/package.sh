#!/bin/bash
set -euo pipefail
version=${1:?pass Grove version}
[[ $version =~ ^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]
source /etc/os-release
qt=6
case "$ID" in
    debian|ubuntu)
        arch=$(dpkg --print-architecture)
        if [[ $ID == ubuntu && $VERSION_ID == 24.04 ]]; then qt=5; fi
        plugins="lib/$(dpkg-architecture -qDEB_HOST_MULTIARCH)/qt$qt/plugins"
        ;;
    fedora) plugins=lib64/qt6/plugins ;;
    arch) plugins=lib/qt6/plugins ;;
    *) echo "Unsupported distribution" >&2; exit 2 ;;
esac
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
src=contrib/filemanagers
out=$PWD/dist
mkdir -p "$out" "$work/debian"
printf 'Source: grove\n' > "$work/debian/control"
deb() {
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

install -Dm644 "$src/grove.py" "$work/nautilus/usr/share/nautilus-python/extensions/grove.py"
cmake -S "$src" -B "$work/build" -DCMAKE_INSTALL_PREFIX=/usr -DQT_MAJOR_VERSION="$qt" \
    -DKDE_INSTALL_PLUGINDIR="$plugins" -DCMAKE_BUILD_TYPE=Release
cmake --build "$work/build" -j2
DESTDIR="$work/dolphin" cmake --install "$work/build"
case "$ID" in
    debian|ubuntu)
        deb files "grove (= $version-1)"
        deb nautilus "grove-files (= $version-1), python3-nautilus (>= 4), nautilus (>= 43), librsvg2-common"
        deps=$(cd "$work" && dpkg-shlibdeps -O dolphin/usr/"$plugins"/kf"$qt"/{overlayicon,kfileitemaction}/*.so)
        dolphin="dolphin (>= 4:24.02), qt6-svg-plugins"
        if [[ $qt == 5 ]]; then dolphin="dolphin (<< 4:24.02), libqt5svg5"; fi
        deb dolphin "grove-files (= $version-1), $dolphin, ${deps#shlibs:Depends=}"
        ;;
    fedora)
        export GROVE_STAGE=$work
        rpmbuild -bb --define "_topdir $work" --define "grove_version $version" "$src/grove-files.spec"
        cp "$work"/RPMS/*/grove-*.rpm "$out/"
        ;;
    arch)
        cp "$src/PKGBUILD" "$work/"
        (cd "$work" && GROVE_VERSION=$version PKGDEST=$out makepkg --force)
        ;;
esac
