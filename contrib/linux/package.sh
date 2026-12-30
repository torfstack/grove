#!/bin/sh
set -eu
umask 022

usage() {
    echo "usage: $0 deb|rpm|arch VERSION [--google-client /absolute/path/to/desktop.json]" >&2
    exit 2
}

case "$#" in
    2) ;;
    4) [ "$3" = --google-client ] || usage ;;
    *) usage ;;
esac
case "$1" in deb|rpm|arch) ;; *) usage ;; esac
case "$2" in *[!0-9.]*) usage ;; esac
printf '%s\n' "$2" | grep -Eq '^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$' || usage
[ "$(go env GOOS)/$(go env GOARCH)" = "linux/$(go env GOHOSTARCH)" ] || {
    echo "Build on the target Linux system" >&2
    exit 1
}
version=$2
out=$PWD/dist
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
root=$work/root
mkdir -p "$root/usr/bin" "$root/usr/share/grove" "$out"
if [ "$#" -eq 4 ]; then
    echo "Packaging a public desktop client. Anyone with this package can read its client ID and secret." >&2
    go run ./internal/packageclient "$4" "$root/usr/share/grove/google-client.json"
fi

go build -trimpath -o "$root/usr/bin/" ./cmd/grove ./cmd/groved ./cmd/grove-tray
go build -trimpath -ldflags "-X github.com/torfstack/grove/internal/desktop.packageVersion=$version" -tags grove_desktop -o "$root/usr/bin/grove-desktop" ./cmd/grove-desktop
install -Dm644 contrib/systemd/groved@.service "$root/usr/lib/systemd/user/groved@.service"
install -Dm644 contrib/linux/org.grove.Desktop.desktop "$root/usr/share/applications/org.grove.Desktop.desktop"
install -Dm644 contrib/linux/org.grove.Desktop.svg "$root/usr/share/icons/hicolor/scalable/apps/org.grove.Desktop.svg"
notices=licenses/grove/THIRD_PARTY_NOTICES.md
if [ "$1" = deb ]; then notices=doc/grove/copyright; fi
install -Dm644 internal/tray/icons/*.svg -t "$root/usr/share/icons/hicolor/scalable/status"
install -Dm644 internal/tray/icons/symbolic/*.svg -t "$root/usr/share/icons/hicolor/symbolic/status"
sh contrib/linux/notices.sh > "$work/notices"
install -Dm644 "$work/notices" "$root/usr/share/$notices"

case "$1" in
    deb)
        mkdir "$root/DEBIAN" "$work/debian"
        printf 'Source: grove\n' > "$work/debian/control"
        deps=$(cd "$work" && dpkg-shlibdeps -O root/usr/bin/*)
        cat > "$root/DEBIAN/control" <<CONTROL
Package: grove
Version: $version-1
Architecture: $(dpkg --print-architecture)
Maintainer: Grove <grove@localhost>
Depends: ${deps#shlibs:Depends=}, xdg-utils
Description: Google Drive sync client with desktop, tray and user daemon
CONTROL
        dpkg-deb --root-owner-group --build "$root" "$out/"
        ;;
    rpm)
        export GROVE_STAGE=$root
        rpmbuild -bb --define "_topdir $work" --define "grove_version $version" contrib/linux/grove.spec
        cp "$work"/RPMS/*/grove-*.rpm "$out/"
        ;;
    arch)
        cp contrib/linux/PKGBUILD "$work/"
        (cd "$work" && GROVE_VERSION=$version PKGDEST=$out makepkg --force)
        ;;
esac
