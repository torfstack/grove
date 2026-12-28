#!/bin/bash
# Exercise the proposed checksum signature workflow using disposable data.
set -euo pipefail
work=$(mktemp -d)
export GNUPGHOME=$work/keys
trap 'gpgconf --kill gpg-agent || true; rm -rf "$work"' EXIT
cd "$work"
mkdir -m700 keys
gpg --batch --pinentry-mode loopback --passphrase '' --quick-generate-key \
    'Grove fixture <fixture@example.invalid>' ed25519 sign 1d
gpg --export > fixture.gpg
printf 'fixture package\n' > package
sha256sum package > SHA256SUMS
gpg --batch --detach-sign SHA256SUMS
verify() {
    gpgv --keyring "$work/fixture.gpg" SHA256SUMS.sig SHA256SUMS &&
        sha256sum --strict -c SHA256SUMS
}
verify
printf 'changed bytes\n' >> package
if verify >/dev/null 2>&1; then exit 1; fi
sha256sum package > SHA256SUMS
if verify >/dev/null 2>&1; then exit 1; fi
echo 'Verified original and rejected modified package and manifest'
