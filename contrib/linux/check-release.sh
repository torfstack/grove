#!/bin/bash
# Container entry point. All package transactions affect only this container.
set -euo pipefail
target=$1
version=$2
export PATH=/opt/go/bin:$PATH GOTOOLCHAIN=local
test -f /.dockerenv
useradd -m builder
chown -R builder /src
client=()
if (( ${3:-0} )); then
    test -s /publisher.json
    client=(--google-client /publisher.json)
fi
build() {
    runuser -u builder -- env PATH="$PATH" GOTOOLCHAIN=local GOFLAGS=-p=4 sh contrib/linux/package.sh "$FORMAT" "$1" "${client[@]}"
}

install_and_check() {
    local expected=$1 file=$2 installed
    case "$FORMAT" in
        deb)
            [[ $(dpkg-deb -f "$file" Architecture) == amd64 ]]
            dpkg -i "$file"
            installed=$(dpkg-query -W -f='${Version}' grove)
            ;;
        rpm)
            [[ $(rpm -qp --qf '%{ARCH}' "$file") == x86_64 ]]
            dnf install -y "$file"
            installed=$(rpm -q --qf '%{VERSION}-%{RELEASE}' grove)
            ;;
        arch)
            bsdtar -xOf "$file" .PKGINFO | grep -Fx 'arch = x86_64'
            pacman -U --noconfirm "$file"
            installed=$(pacman -Q grove | cut -d' ' -f2)
            ;;
    esac
    [[ $installed == "$expected-1" || $installed == "$expected-1."* ]]
    sh contrib/linux/check-layout.sh /
    local installed_client=/usr/share/grove/google-client.json
    if (( ${#client[@]} )); then
        cmp -s /publisher.json "$installed_client"
        runuser -u builder -- test -r "$installed_client"
    else
        test ! -e "$installed_client"
    fi
    [[ $(/usr/bin/grove-desktop --version) == "$expected" ]]
}

build 0.0.0
install_and_check 0.0.0 "$PWD"/dist/grove*
mv dist baseline
build "$version"
files=(dist/grove*)
[[ ${#files[@]} == 1 && -s ${files[0]} ]]
asset="$target-${files[0]#dist/}"
install_and_check "$version" "$PWD/${files[0]}"
install -m644 "${files[0]}" "/out/$asset"
cd /out
sha256sum "$asset" > "$asset.sha256"
