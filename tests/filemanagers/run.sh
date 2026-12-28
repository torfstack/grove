#!/bin/bash
set -euo pipefail
test "$(uname -sm)" = "Linux x86_64"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
docker build --target debian -t grove-release-debian - < contrib/linux/release.Dockerfile
docker build -t grove-filemanagers - < tests/filemanagers/Dockerfile
build() {
    git archive HEAD | docker run --rm -i --user "$(id -u):$(id -g)" \
        -v "$(go env GOROOT):/opt/go:ro" -v "$work:/out" "$1" bash -ec '
        export HOME=/tmp PATH=/opt/go/bin:$PATH GOTOOLCHAIN=local
        mkdir /tmp/src && cd /tmp/src
        tar xf -
        if [[ $1 == base ]]; then
            sh contrib/linux/package.sh deb 0.0.1
        else
            bash contrib/filemanagers/package.sh 0.0.1
            go test -c -o /out/fixture.test ./internal/syncengine
        fi
        cp dist/*.deb /out/
    ' -- "$2"
}
build grove-release-debian base
build grove-filemanagers extensions
docker run --network none --rm -v "$work:/packages:ro" -v "$PWD/tests/filemanagers:/source:ro" \
    grove-filemanagers timeout 150 bash /source/guest.sh
