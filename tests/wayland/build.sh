#!/bin/bash
set -euo pipefail
out=${1:?temporary output directory required}
git archive HEAD | docker run --rm -i --user "$(id -u):$(id -g)" \
    -v "$(go env GOROOT):/opt/go:ro" -v "$out:/out" grove-release-debian bash -euc '
    export HOME=/tmp PATH=/opt/go/bin:$PATH GOTOOLCHAIN=local
    mkdir /tmp/src && cd /tmp/src
    tar xf -
    go test -c -o /out/drive.test ./cmd/groved
    sed -i "s|https://www.googleapis.com/drive/v3|http://127.0.0.1:8899/drive/v3|" internal/drive/client.go
    go build -o /out/groved ./cmd/groved
    go build -tags grove_desktop -o /out/grove-desktop ./cmd/grove-desktop
'
