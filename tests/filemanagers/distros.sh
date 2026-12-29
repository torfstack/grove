#!/bin/bash
set -euo pipefail
target=${1:?pass ubuntu, fedora or arch}
case "$target" in ubuntu|fedora|arch) ;; *) exit 2 ;; esac
docker build --target "$target" -t grove-release-"$target" - < contrib/linux/release.Dockerfile
docker build --target "$target" -t grove-files-"$target" - < tests/filemanagers/distros.Dockerfile
git archive HEAD | docker run --rm -i -v "$(go env GOROOT):/opt/go:ro" grove-files-"$target" bash -ec '
    mkdir /src && cd /src && tar xf -
    export PATH=/opt/go/bin:$PATH GOTOOLCHAIN=local
    bash tests/filemanagers/packages.sh "$1"
' -- "$target"
