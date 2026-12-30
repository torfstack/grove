#!/bin/bash
# Build the checked-out commit and test the upgrade in a disposable container.
set -euo pipefail
target=${1:?distribution required}
version=${2:?version required}
case "$target" in debian|ubuntu|fedora|arch) ;; *) exit 2 ;; esac
[[ $version =~ ^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ && $version != 0.0.0 ]]
[[ $(uname -m) == x86_64 ]]
mounts=()
case $# in
    2|3) ;;
    5)
        [[ $4 == --google-client ]]
        echo 'The installed Google client will be readable by everyone with this package.' >&2
        stage=$(mktemp -d)
        trap 'rm -rf "$stage"' EXIT
        go run ./internal/packageclient "$5" "$stage/client.json"
        chmod 644 "$stage/client.json"
        mounts=(--mount "type=bind,source=$stage/client.json,target=/publisher.json,readonly")
        ;;
    *) exit 2 ;;
esac
image=grove-release-$target
docker build --target "$target" -t "$image" - < contrib/linux/release.Dockerfile
out=${3:-$PWD/dist}/$target
mkdir -p -- "$out"
out=$(realpath -- "$out")
test -z "$(ls -A "$out")"
git archive HEAD | docker run --rm -i "${mounts[@]}" \
    -v "$(go env GOROOT):/opt/go:ro" -v "$out:/out" \
    "$image" bash -ec 'mkdir /src && cd /src && tar xf - && bash contrib/linux/check-release.sh "$@"' -- "$target" "$version" "${#mounts[@]}"
