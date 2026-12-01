# Linux desktop setup and status

Approved direction, 2026-12-01. See [spec 000017](../spec/000017-linux-desktop-design.md).

Grove uses a Wails window for first-run setup and offline status on Linux.
One desktop-managed download profile can bind My Drive or an owned folder
and use the shared engine's selection rules. The desktop uses the system
browser and a user- or distributor-supplied Google Desktop OAuth client.

The user service owns background sync and survives window closure. The setup
review shows the login option enabled by default. The desktop renders a
private per-instance unit from the existing template and checks the loaded
unit, daemon executable and arguments, and profile lease before reporting
startup complete. This accommodates configuration directories outside the
systemd template's default path and locally built binaries.

The desktop command is an opt-in Linux build with pinned Wails v3.1.0 and
GTK4/WebKitGTK 6.0. The CLI, daemon and tray retain their existing build
requirements. The window uses embedded assets and does not load external
pages.
