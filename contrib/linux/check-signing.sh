#!/bin/bash
# Exercise the proposed checksum signature workflow using disposable data.
set -euo pipefail
work=$(mktemp -d)
export GNUPGHOME=$work/keys
trap 'gpgconf --kill gpg-agent || true; rm -rf "$work"' EXIT
script=$(realpath "$(dirname "$0")/manifest.sh")
cd "$work"
mkdir -m700 keys
gpg --batch --pinentry-mode loopback --passphrase '' --quick-generate-key \
    'Grove fixture <fixture@example.invalid>' ed25519 sign 1d
gpg --export > fixture.gpg
fingerprint=$(gpg --list-keys --with-colons | awk -F: '$1=="fpr" {print $10; exit}')
deb=debian-grove_0.0.2-1_amd64.deb
for file in "$deb" ubuntu-grove_0.0.2-1_amd64.deb fedora-grove-0.0.2-1.fc45.x86_64.rpm arch-grove-0.0.2-1-x86_64.pkg.tar.zst; do
    printf '%s\n' "$file" > "$file"
done
bash "$script" sign 0.0.2 "$fingerprint"
verify() {
    bash "$script" verify "$1" "$2" "$work/fixture.gpg"
}
for target in debian ubuntu fedora arch; do
    verify 0.0.2 "$target"
done
mkdir single
cp "$deb" SHA256SUMS* single/
cd single
verify 0.0.2 debian
cp "$deb" debian-grove_0.0.3-1_amd64.deb
if verify 0.0.3 debian >/dev/null 2>&1; then exit 1; fi
if verify 0.0.2 arch >/dev/null 2>&1; then exit 1; fi
printf 'changed bytes\n' >> "$deb"
if verify 0.0.2 debian >/dev/null 2>&1; then exit 1; fi
sha256sum "$deb" > SHA256SUMS
if verify 0.0.2 debian >/dev/null 2>&1; then exit 1; fi
echo 'Verified all four targets and rejected version, target, package and manifest changes'
