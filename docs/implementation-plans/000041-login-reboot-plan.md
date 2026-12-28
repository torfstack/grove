# Graphical login and reboot plan

Implement the [guest acceptance design](../spec/000041-login-reboot-design.md).

1. Build the committed Linux desktop, fixture helpers and a daemon with
   a loopback Drive URL. Use Docker to prepare Debian and QEMU.
2. Seed a disposable profile. Enable the daemon and add a separate XDG
   autostart entry for the tray. Boot into LightDM with a virtual X server.
3. Check session, process, tray and sync evidence before and after a
   guest-only reboot. Reject a missing previous download or unchanged
   boot ID. Require both reboot and completion markers.
4. Exercise [the mise task](../TESTBED.md#graphical-login-and-reboot)
   and the regular, race and lint checks independently.
