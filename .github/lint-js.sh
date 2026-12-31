#!/usr/bin/env bash
set -euo pipefail

app=cmd/grove-desktop/assets/app.js
.github/js/node_modules/.bin/eslint --config .github/js/eslint.config.cjs "$app" cmd/grove-desktop/assets/{companion,preferences}.js tests/desktop/fixture.js
# The package test appends its actions to the module before building Wails.
cat "$app" tests/packaged/actions.js |
    .github/js/node_modules/.bin/eslint --config .github/js/eslint.config.cjs --stdin --stdin-filename tests/packaged/actions.js
