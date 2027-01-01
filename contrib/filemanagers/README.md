# Grove in Nautilus and Dolphin

Optional local packages target Debian 13, Ubuntu 24.04, Fedora 45 and Arch Linux on x86-64. Build on the target distribution. Ubuntu 24.04 uses Qt 5 and KDE Frameworks 5. The other targets use Qt 6 and KDE Frameworks 6. The add-ons are separate from the release workflow.

## Build and install

Use a trusted checkout and the same numeric version as the [Grove desktop package](../linux/README.md). Install Grove first, then build the add-ons from the repository root with the pinned Go toolchain.

```sh
# Debian 13
sudo apt install build-essential dpkg-dev cmake extra-cmake-modules qt6-base-dev libkf6kio-dev
# Ubuntu 24.04
sudo apt install build-essential dpkg-dev cmake extra-cmake-modules qtbase5-dev libkf5kio-dev
# Fedora 45
sudo dnf install gcc-c++ rpm-build cmake extra-cmake-modules qt6-qtbase-devel kf6-kio-devel
# Arch Linux
sudo pacman -S --needed base-devel cmake extra-cmake-modules kio
```

Choose the dependency command for your system. Run `mise exec -- bash contrib/filemanagers/package.sh 0.0.1` as a regular user. Install the matching helper and either or both extensions from a clean build directory.

```sh
# Debian or Ubuntu
sudo apt install ./dist/grove-{files,nautilus,dolphin}_0.0.1-1_amd64.deb
# Fedora
sudo dnf install ./dist/grove-{files,nautilus,dolphin}-0.0.1-1.fc45.x86_64.rpm
# Arch
sudo pacman -U ./dist/grove-{files,nautilus,dolphin}-0.0.1-1-x86_64.pkg.tar.zst
```

These examples use Bash brace expansion. Remove the unwanted extension from the braces to install just one. Upgrade installed extensions together with Grove. Close and restart the file manager after installation, upgrades or removal. Finish any file operations before quitting.

## Use

Right-click the primary folder of a Drive shortcut for **Open shared folder
in Google Drive**. With the verified service running, choose **Keep shared
folder offline** or **Stop syncing shared folder**. Stopping leaves existing
files on disk. Manage two-way sync in [Grove Home](../../docs/DESKTOP.md#share-your-edits).
Online-only directories show the orange offline emblem until downloaded.

Browse a folder registered through desktop setup for account 1 or 2. Right-click a single local item to open the owning account's status window. **Sync Grove account now** requests a normal sync of the whole account, including configured two-way changes. It requires the running, verified service. Missing or stale services cannot be started by this action. Use Grove's status window to check the result.

| Emblem | Meaning |
| --- | --- |
| Green check | Tracked at the last successful sync with no newer content or metadata change detected |
| Blue clock | New, changed, syncing, or awaiting reconciliation |
| Gray minus | Outside the selection, ignored or in the local Google document collection |
| Orange cross | Daemon absent, paused, stopping, failed or unavailable |
| Red exclamation | Unresolved conflict here or below this folder |

Exclusions and conflicts take precedence over availability. Folder checks describe the folder entry. A green check is a local estimate. Grove checks Linux inode change time as well as size and modification time. This catches edits that preserve modification time. Metadata changes such as permission updates can also show as pending until the next sync. Remote changes can go unnoticed until Drive reports them. Grove verifies content during sync. Wait ten seconds and reload the folder to refresh cached emblems. For very large profiles, Dolphin may omit the menu if the lookup exceeds 250 ms.

If the shared account registry is missing or disagrees with desktop setup, the helper returns no badges and rejects cached actions. Remote URLs, symlinks, CLI-only profiles and multiple selections have no account actions. No account credentials or Drive requests are required to draw emblems.

## Remove

Remove the installed extension packages, then remove the shared helper when neither extension is needed.

```sh
sudo apt remove grove-nautilus grove-dolphin
sudo apt remove grove-files
# Fedora
sudo dnf remove grove-nautilus grove-dolphin grove-files
# Arch
sudo pacman -R grove-nautilus grove-dolphin grove-files
```

Omit packages you did not install. Removal leaves the desktop, profiles, services and local data intact.
