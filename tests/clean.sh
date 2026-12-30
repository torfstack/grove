#!/usr/bin/env bash
set -euo pipefail

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
export PATH="$work:$PATH" LOG="$work/actions" DOCKER_HOST=unix:///fixture DOCKER_CONTEXT=
cat > "$work/go" <<'GO'
#!/bin/bash
case "$*" in
    "env GOCACHE") echo /fixture ;;
    *) echo "go $*" >> "$LOG" ;;
esac
GO
cat > "$work/docker" <<'DOCKER'
#!/bin/bash
case "$*" in
    "image ls "*)
        printf '%s\n' grove-files-arch:latest grove-login-guest:latest \
            grove-release-fedora:custom grove-other:latest postgres:latest ;;
    "ps -aq --filter ancestor=grove-login-guest:latest") echo stopped ;;
    "ps -aq --filter ancestor=grove-files-arch:latest") ;;
    *) echo "docker $*" >> "$LOG" ;;
esac
DOCKER
chmod +x "$work/go" "$work/docker"

bash contrib/clean.sh --dry-run > "$work/preview"
grep -Fxq 'Would remove grove-files-arch:latest' "$work/preview"
grep -Fxq 'Keeping grove-login-guest:latest (in use)' "$work/preview"
if bash contrib/clean.sh --all 2>/dev/null; then exit 1; fi
test ! -e "$LOG"

bash contrib/clean.sh
diff -u - "$LOG" <<'EXPECTED'
go clean -cache
docker image rm --no-prune grove-files-arch:latest
EXPECTED

: > "$LOG"
DOCKER_HOST=ssh://fixture bash contrib/clean.sh
test "$(cat "$LOG")" = 'go clean -cache'
