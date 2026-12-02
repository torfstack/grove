# Linux desktop tray lifecycle

Approved 2026-12-01. See [spec 000018](../spec/000018-linux-desktop-tray-design.md).

The Linux desktop process hosts the existing Go tray backend alongside its
Wails window. A compatible tray host keeps the process reachable after window
closure. Open Grove and a second normal launch restore the existing window.
Quit Grove leaves sync running.

The graphical tray launch is optional and separate from login-time sync.
CLI-managed profiles can continue to use the standalone companion. Both
presentations use the same D-Bus profile identity to avoid duplicate icons.
