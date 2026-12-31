#!/usr/bin/env bash
set -euo pipefail

bun --bun frontend/node_modules/eslint/bin/eslint.js --config frontend/eslint.config.js \
    frontend/src frontend/vite.config.ts frontend/eslint.config.js tests/desktop/fixture.js tests/packaged/actions.ts
cd frontend
bun --bun run check
