# Linux desktop tray integration

Status: approved, 2026-12-01.

Grove uses one Linux desktop binary for the setup window and Waybar icon.
The desktop reuses the existing [Go tray backend](000014-linux-freedesktop-tray-design.md).
The daemon owns scheduled sync and supports operation without a graphical
session.

- A normal launch opens the window. Once a desktop profile exists, the tray
  publishes its status through a compatible host.
- With a usable host, closing the window hides it. Open Grove brings the
  window back. Quit Grove exits the desktop process while sync continues.
  The icon shows when the daemon is stopped and retains validated controls.
- Without a tray host, closing the window exits the desktop process.
  Watcher restarts recover registration. A second normal launch can show
  the window when the original instance is hidden.
- Tray-only mode launches in a graphical session without showing a window.
  Before setup it exits without starting sync. A normal launch activates
  the existing instance.
- Start sync at login controls systemd independently. Document optional Sway
  autostart for the tray without editing the user's configuration.
- Keep the standalone tray for CLI-managed profiles and other platforms.
  Both Linux presentations share the profile identity so only one can own
  an icon.

Verify window activation and exit, watcher recovery, duplicate launches,
standalone contention, and daemon independence with disposable local data.
This slice needs no live Drive access.
