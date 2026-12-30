#!/bin/bash
# Rehearse a configured upgrade without a Google account or distributable output.
set -euo pipefail
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
printf '%s\n' '{"installed":{"client_id":"test.apps.googleusercontent.com","client_secret":"fixture","token_uri":"discard"}}' > "$work/client.json"
bash contrib/linux/release.sh "${1:-debian}" 0.0.2 "$work" --google-client "$work/client.json"
(cd "$work/${1:-debian}" && sha256sum --check ./*.sha256)
