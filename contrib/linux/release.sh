#!/bin/bash
# Build the checked-out commit and test the upgrade in a disposable container.
set -euo pipefail
target=${1:?distribution required}
version=${2:?version required}
case "$target" in debian|ubuntu|fedora|arch) ;; *) exit 2 ;; esac
[[ $version =~ ^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ && $version != 0.0.0 ]]
[[ $(uname -m) == x86_64 ]]
image=grove-release-$target
docker build --target "$target" -t "$image" - < contrib/linux/release.Dockerfile
out=${3:-$PWD/dist}/$target
mkdir -p "$out"
test -z "$(ls -A "$out")"
git archive HEAD | docker run --rm -i \
    -v "$(go env GOROOT):/opt/go:ro" -v "$out:/out" \
    "$image" bash -ec 'mkdir /src && cd /src && tar xf - && bash contrib/linux/check-release.sh "$@"' -- "$target" "$version"
