#!/bin/sh
# Check a native package after installation or extraction.
set -eu
root=${1:?pass the installation root}
for name in grove groved grove-desktop grove-tray; do
    test -x "$root/usr/bin/$name"
    "$root/usr/bin/$name" --help >/dev/null 2>&1
done
launcher="$root/usr/share/applications/org.grove.Desktop.desktop"
desktop-file-validate "$launcher"
grep -Fxq 'Exec=/usr/bin/grove-desktop' "$launcher"
grep -Fxq 'Icon=org.grove.Desktop' "$launcher"
test -s "$root/usr/share/icons/hicolor/scalable/apps/org.grove.Desktop.svg"
test -s "$root/usr/share/doc/grove/copyright" ||
    test -s "$root/usr/share/licenses/grove/THIRD_PARTY_NOTICES.md"
cmp contrib/systemd/groved@.service "$root/usr/lib/systemd/user/groved@.service"
