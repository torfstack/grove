#!/usr/bin/env bash
set -euo pipefail

case "$#:${1:-}" in
    0:) preview=false ;;
    1:--dry-run) preview=true ;;
    *) echo "Usage: mise run clean [-- --dry-run]" >&2; exit 2 ;;
esac

cache=$(go env GOCACHE)
echo "Go build cache (shared across projects): $cache"
if ! "$preview"; then
    go clean -cache
fi

if ! command -v docker >/dev/null; then
    echo "Docker not installed, skipping images."
    exit 0
fi

endpoint=${DOCKER_HOST:-}
if [[ -z $endpoint || -n ${DOCKER_CONTEXT:-} ]]; then
    endpoint=$(docker context inspect --format '{{.Endpoints.docker.Host}}')
fi
if [[ $endpoint != unix://* ]]; then
    echo "Skipping Docker images outside a local Unix socket." >&2
    exit 0
fi

images=$(docker image ls --format '{{.Repository}}:{{.Tag}}')
for name in grove-files-{ubuntu,fedora,arch} grove-filemanagers \
    grove-wayland-vm grove-login-guest grove-wayland grove-wayland-extra grove31-boot \
    grove-release-{debian,ubuntu,fedora,arch}; do
    tag=$name:latest
    if ! grep -Fxq "$tag" <<< "$images"; then
        continue
    fi
    containers=$(docker ps -aq --filter "ancestor=$tag")
    if [[ -n $containers ]]; then
        echo "Keeping $tag (in use)"
    elif "$preview"; then
        echo "Would remove $tag"
    else
        docker image rm --no-prune "$tag"
    fi
done
