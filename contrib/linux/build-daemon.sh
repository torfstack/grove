#!/bin/sh
set -eu

mkdir -p bin
if [ "$(go env GOHOSTOS)" != linux ] || [ "$(go env GOOS)" != linux ] || [ "$(go env GOHOSTARCH)" != "$(go env GOARCH)" ]; then
    go build -o bin/groved ./cmd/groved
    if [ "${1:-}" = desktop ]; then
        go build -tags grove_desktop -o bin/grove-desktop ./cmd/grove-desktop
    fi
    exit 0
fi

stage=$(mktemp -d bin/.build.XXXXXXXX)
trap 'rm -rf "$stage"' EXIT
go build -o "$stage/groved" ./cmd/groved
if [ "${1:-}" = desktop ]; then
    go build -tags grove_desktop -o "$stage/grove-desktop" ./cmd/grove-desktop
fi
go run ./cmd/grove-devbuild "$stage/groved"
if [ "${1:-}" = desktop ]; then
    mv -f "$stage/grove-desktop" bin/grove-desktop
fi
