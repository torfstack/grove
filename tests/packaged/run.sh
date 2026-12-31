#!/bin/bash
set -euo pipefail
test "$(uname -sm)" = "Linux x86_64"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
git archive HEAD frontend tests/packaged/actions.ts | tar -x -C "$work"
(
    cd "$work/frontend"
    bun install --frozen-lockfile --ignore-scripts
    bun --bun run build --mode packaged
)
docker build --target debian -t grove-release-debian - < contrib/linux/release.Dockerfile
docker build -t grove-login-guest - < tests/guest/Dockerfile
git archive HEAD | docker run --rm -i --user "$(id -u):$(id -g)" \
    -v "$(go env GOROOT):/opt/go:ro" -v "$work:/out" grove-release-debian bash -euc '
    export HOME=/tmp PATH=/opt/go/bin:$PATH GOTOOLCHAIN=local
    mkdir /tmp/src && cd /tmp/src
    tar xf -
    sed -i "s|https://www.googleapis.com/drive/v3|http://127.0.0.1:8899/drive/v3|" internal/drive/client.go
    cp /out/frontend/packaged/app.js cmd/grove-desktop/assets/app.js
    sh contrib/linux/package.sh deb 0.0.1
    dpkg-deb -x dist/*.deb /out/pkg
'
cp tests/packaged/{drive.py,check.sh,session.sh} "$work/"
cp tests/guest/prepare.sh "$work/"
docker run --network none --rm -v "$work:/fixture:ro" grove-login-guest \
    bash /fixture/prepare.sh | tee "$work/serial.log"
grep -q GROVE_PACKAGE_PASS "$work/serial.log"
