#!/bin/bash
# Build the committed tree. Only QEMU sees the guest user and systemd units.
set -euo pipefail
test "$(uname -sm)" = "Linux x86_64"
echo "Testing committed Grove sources at $(git rev-parse --short HEAD)"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
docker build --target debian -t grove-release-debian - < contrib/linux/release.Dockerfile
docker build -t grove-login-guest - < tests/guest/Dockerfile

git archive HEAD | docker run --rm -i --user "$(id -u):$(id -g)" \
    -v "$(go env GOROOT):/opt/go:ro" -v "$work:/out" grove-release-debian bash -euc '
    export HOME=/tmp PATH=/opt/go/bin:$PATH GOTOOLCHAIN=local
    mkdir /tmp/src && cd /tmp/src
    tar xf -
    cp tests/guest/{prepare,session,check}.sh contrib/systemd/groved@.service /out/
    go build -tags grove_desktop -o /out/grove-desktop ./cmd/grove-desktop
    go test -c -o /out/drive.test ./cmd/groved
    go test -c -o /out/watcher.test ./internal/tray
    # Change the API endpoint only in this throwaway daemon build.
    sed -i "s|https://www.googleapis.com/drive/v3|http://127.0.0.1:8899/drive/v3|" internal/drive/client.go
    grep -Fq "http://127.0.0.1:8899/drive/v3" internal/drive/client.go
    go build -o /out/groved ./cmd/groved
'
docker run --network none --rm -v "$work:/fixture:ro" grove-login-guest \
    bash /fixture/prepare.sh | tee "$work/serial.log"
grep -q GROVE_GUEST_REBOOT "$work/serial.log"
grep -q GROVE_GUEST_PASS "$work/serial.log"
