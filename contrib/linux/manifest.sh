#!/bin/bash
# Run in a private staging directory. Never run this signer in a build job.
set -euo pipefail
export LC_ALL=C
[[ $# == 3 || $# == 4 ]] || exit 2
version=$2
[[ $version =~ ^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ && $version != 0.0.0 ]]
package() {
    local files
    case "$1" in
        debian|ubuntu) files=("$1-grove_${version}-1_amd64.deb") ;;
        fedora) files=(fedora-grove-"$version"-1*.x86_64.rpm)
            [[ ${files[0]} == "fedora-grove-$version-1.fc45.x86_64.rpm" ||
               ${files[0]} == "fedora-grove-$version-1.x86_64.rpm" ]] || exit 1 ;;
        arch) files=("arch-grove-$version-1-x86_64.pkg.tar.zst") ;;
        *) exit 2 ;;
    esac
    [[ ${#files[@]} == 1 && -f ${files[0]} && -s ${files[0]} && ! -L ${files[0]} ]] || exit 1
    sha256sum "${files[0]}"
}
case "$1" in
    sign)
        [[ $# == 3 && $3 =~ ^[A-Fa-f0-9]{40}$ && ! -e SHA256SUMS.sig ]]
        set -C
        for target in debian ubuntu fedora arch; do
            package "$target"
        done > SHA256SUMS
        gpg --batch --local-user "$3" --output SHA256SUMS.sig --detach-sign SHA256SUMS
        ;;
    verify)
        [[ $# == 4 && $4 == /* && -s $4 && -f SHA256SUMS && -f SHA256SUMS.sig ]]
        gpgv --keyring "$4" SHA256SUMS.sig SHA256SUMS
        entry=$(package "$3")
        grep -Fx -- "$entry" SHA256SUMS
        ;;
    *) exit 2 ;;
esac
