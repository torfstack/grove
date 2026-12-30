# Install Grove on Linux

These local pre-alpha packages are unsigned. Build from a trusted checkout
on the target distribution and architecture. The examples use local test
versions. There is no public repository or automatic updater.

## Versioned builds

Review [release gates and the signing rehearsal](../../docs/decisions/0043-release-readiness.md) before distribution.

The Linux release workflow runs a dry run for packaging PRs and manual
dispatches. A push of a tag like `v0.1.0` builds that version from the
tagged commit and stages a draft prerelease after all four upgrades pass.
The packages are unsigned and use the Google client file picker. Review
the release prerequisites in [decision 33](../../docs/decisions/0033-desktop-google-sign-in.md)
before public distribution.

Download only the matching package and checksum into an empty directory.
Run `sha256sum -c ./*.sha256` there and check for OK. Choose one command
on an x86-64 system, then follow the graphical setup instructions below.

| Target | Install or upgrade |
| --- | --- |
| Debian 13 | `sudo apt install ./debian-grove_*.deb` |
| Ubuntu 24.04 | `sudo apt install ./ubuntu-grove_*.deb` |
| Fedora 45 | `sudo dnf install ./fedora-grove-*.rpm` |
| Arch Linux | `sudo pacman -U ./arch-grove-*.pkg.tar.zst` |

For a local dry run on x86-64 Linux with Docker and the pinned Go toolchain,
run `mise exec -- bash contrib/linux/release.sh debian 0.0.2` from the
repository root. Choose `ubuntu`, `fedora` or `arch` for the other targets.
The script builds committed HEAD and needs an empty `dist/<target>` directory.

## Build and install

Use a regular user with mise, the pinned Go toolchain (`mise install`),
a C compiler, pkg-config, GTK4 and WebKitGTK 6.0 development files. Choose
one row. Run the build from the repository root. The install examples
assume x86-64 and a single matching artifact in `dist/`.

| System | Build prerequisites beyond mise | Build | Install |
| --- | --- | --- | --- |
| Debian / Ubuntu | `build-essential dpkg-dev pkg-config libgtk-4-dev libwebkitgtk-6.0-dev` | `mise run package-linux deb 0.0.1` | `sudo apt install ./dist/grove_0.0.1-1_amd64.deb` |
| Fedora | `gcc gcc-c++ pkgconf-pkg-config gtk4-devel webkitgtk6.0-devel rpm-build` | `mise run package-linux rpm 0.0.1` | `sudo dnf install ./dist/grove-0.0.1-1*.x86_64.rpm` |
| Arch | `base-devel gtk4 webkitgtk-6.0 xdg-utils` | `mise run package-linux arch 0.0.1` | `sudo pacman -U ./dist/grove-0.0.1-1-x86_64.pkg.tar.zst` |

Use a graphical session with a systemd user manager, D-Bus and a web
browser. Run `systemctl --user daemon-reload` as your normal user. Start
**Grove** from the applications menu or run `/usr/bin/grove-desktop`.
Follow the [setup guide](../../docs/DESKTOP.md#linux-desktop-setup-and-status).
Packages built with the commands above use a file picker unless a developer override is set.

The package installs `grove`, `groved`, `grove-desktop` and `grove-tray`
in `/usr/bin`, a launcher under `/usr/share/applications`, a scalable
hicolor icon and `/usr/lib/systemd/user/groved@.service`. Desktop setup
manages a separate user instance. **Start sync at login** controls the
daemon. The desktop includes its own tray. For tray startup under Sway,
use `exec /usr/bin/grove-desktop --tray-only`. The separate `grove-tray`
command serves CLI-managed profiles.

A previous source setup may pin a different executable. Inspect
`systemctl --user cat groved@desktop.service` before switching. Grove
refuses conflicting units. Keep the old setup intact and use a separate
Linux user for testing if necessary. There is no automatic migration.

## Rehearse a configured upgrade

From a trusted checkout on Linux x86-64 with Docker and the pinned Go toolchain,
run `mise run test-configured-release` for a disposable Debian installation.
The test builds two versions with the same synthetic client, checks the installed
file after each transaction and discards the packages. It makes no Google requests.

For an authorized local build, review the client requirements below first.
Use a fresh output directory and a client file outside the checkout.
Run from a clean tree at the reviewed commit. The container builds committed HEAD.
The host reduces the input to the two public desktop fields before mounting it
read-only. Anyone with a package can extract both fields.

```sh
mise exec -- bash contrib/linux/release.sh debian 0.0.2 dist/configured --google-client /absolute/path/to/desktop.json
```

Choose `debian`, `ubuntu`, `fedora` or `arch`. Use the matching versioned install
command above from the output subdirectory. Open Grove and check that **Sign in
with Google** starts browser consent without a file picker. Follow the
[first sync guide](../../docs/DESKTOP.md#linux-desktop-setup-and-status).
For live acceptance, verify refresh after an upgrade with the same approved client.
The hosted draft workflow still builds without a client.

## Configure Google sign-in

A distributor can provide a Google Desktop app client when building
a package. The resulting package exposes the client ID and desktop
client secret to every recipient. Use only a client approved for public
distribution. Review the [Google release checklist](../../docs/decisions/0033-desktop-google-sign-in.md)
before publishing. No production client is included in this repository.

```sh
mise run package-linux deb 0.0.1 --google-client /absolute/path/to/desktop.json
```

Use the same option for `rpm` and `arch`. Keep the source file outside
the checkout. Only the two installed-app fields are staged in
`/usr/share/grove/google-client.json`. Supply the same identity for
upgrades. Removing or replacing it can prevent existing grants refreshing.
Never use a user token, test account credential or server secret as input.

For private development, set `GROVE_GOOGLE_CLIENT_FILE` to an absolute
client file path when launching the desktop. Quit any existing desktop
process first. This overrides the package default for new sign-ins.
**Advanced sign-in options** lets you select a different client for a
specific sign-in. Keep the chosen file available to the background daemon.

## Upgrade

1. Build a higher version such as `0.0.2` from the updated source.
2. Quit Grove from the tray and close standalone tray processes. For each
   affected user, note which Grove services are running with
   `systemctl --user list-units 'groved@*'`. Stop those instances, for
   example `systemctl --user stop groved@desktop.service`. Wait for clean
   shutdown. Leave login enablement unchanged.
3. Repeat the install command with the new filename. Run
   `systemctl --user daemon-reload` in each affected session. Start only
   previously running instances and reopen Grove. Check sync status and
   the login preference. An upgrade leaves existing processes on old code
   until they exit.

## Remove

Quit Grove. For each user disable and stop their configured instances,
for example `systemctl --user disable --now groved@desktop.service`.
Remove any manual Sway startup entry. Use `sudo apt remove grove`,
`sudo dnf remove grove` or `sudo pacman -R grove`, then run
`systemctl --user daemon-reload`. User units, OAuth credentials, profile
state and synced files remain. Removal does not revoke Google access.

## Rehearse signed updates

Hosted drafts are unsigned. Run `mise run test-release-signing` with GnuPG
and GNU coreutils to exercise the full procedure using disposable keys and
synthetic files. No signing key belongs in a package build or CI job.

For a future authorized release, use a trusted checkout and an empty private
staging directory. Copy in the four reviewed, target-prefixed x86-64 packages
from the same commit and version. Check their provenance before signing.
On the separate signing machine, set `GROVE_SIGNER` to the approved primary
key's full 40-digit fingerprint. From that directory run

```sh
bash /path/to/grove/contrib/linux/manifest.sh sign 0.1.0 "$GROVE_SIGNER"
```

Distribute the resulting `SHA256SUMS` and `SHA256SUMS.sig` alongside the four
packages. The signature covers the manifest. Native packages remain unsigned.

For a manual update, independently confirm the current publisher fingerprint,
validity and intended newer version. Use a dedicated binary public keyring
containing only that trusted key. [gpgv](https://www.gnupg.org/documentation/manuals/gnupg/gpgv.html)
trusts every key in the supplied keyring and does not check revocation or expiry.
Download both manifest files and just your package into a private, empty directory.
Using the script from a trusted checkout, run for example

```sh
bash /path/to/grove/contrib/linux/manifest.sh verify 0.1.0 debian /absolute/path/to/publisher.gpg
```

Substitute the expected version and target (`debian`, `ubuntu`, `fedora` or
`arch`). Stop on any error. Follow the [upgrade procedure](#upgrade) using
only the exact verified filename. Preserve the Google client identity across
upgrades. The verifier cannot determine whether a release is current.
