# Wayland session checks

Follow the [Wayland design](../spec/000046-wayland-design.md).

1. Build the committed Linux binaries with a loopback Drive endpoint in a disposable tree.
2. Boot each Debian guest with no NIC. Start a virtual GNOME display or nested KWin, kded6 and Plasma.
3. Require a Wayland toplevel, successful second launch and original process survival. Inspect tray availability and request a daemon notification.
4. Terminate the window process and require another completed sync. Propagate missing success markers and discard the guest disks.
