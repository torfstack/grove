#!/bin/bash
set -euo pipefail
test "$(uname -sm)" = "Linux x86_64"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
docker build --target debian -t grove-release-debian - < contrib/linux/release.Dockerfile
docker build -t grove-wayland-vm - < tests/wayland/Dockerfile
bash tests/wayland/build.sh "$work"
for shell in GNOME KDE; do
    docker run --network none --rm -v "$work:/fixture:ro" \
        -v "$PWD/tests/wayland:/source:ro" grove-wayland-vm \
        bash /source/session-run.sh "$shell" | tee "$work/$shell.log"
    grep -Fq "$shell independent daemon PASS" "$work/$shell.log"
done
