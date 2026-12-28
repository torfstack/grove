#!/bin/sh
# Use the dependency graph of the Linux commands, including Wails.
set -eu
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
go list -deps -tags grove_desktop -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}} {{.Dir}}{{end}}{{end}}' ./cmd/... > "$work/modules"
LC_ALL=C sort -u "$work/modules" > "$work/unique"
test -s "$work/unique"
cat THIRD_PARTY_NOTICES.md
printf '\n## Go runtime and standard library\n\n'
goroot=$(go env GOROOT)
cat "$goroot/LICENSE"
while read -r module version directory; do
    test -n "$directory"
    printf '\n## %s %s\n\n' "$module" "$version"
    license=$directory/LICENSE
    if ! test -s "$license"; then license=$directory/LICENSE.txt; fi
    if ! test -s "$license"; then
        echo "Missing license for $module" >&2
        exit 1
    fi
    cat "$license"
    if test -s "$directory/NOTICE"; then cat "$directory/NOTICE"; fi
done < "$work/unique"
