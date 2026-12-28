# Install Grove on Linux

These local pre-alpha packages are unsigned. Build from a trusted checkout
on the target distribution and architecture. The examples use local test
versions. There is no public repository or automatic updater.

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
Follow the [setup guide](../../README.md#linux-desktop-setup-and-status).
The installed app still needs a Google Desktop OAuth client.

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
