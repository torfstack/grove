# Graphical login and reboot acceptance

[GROV-31](https://torfstack.atlassian.net/browse/GROV-31) extends the
[console login test](000037-sync-reliability-design.md) to a full Linux
boot with a display manager, user manager and virtual screen. The
[desktop and tray](../decisions/0018-linux-desktop-tray.md) must start
independently of the enabled sync daemon.

Use a disposable guest disk and test account. Keep the guest offline,
with a synthetic Drive endpoint and a simulated StatusNotifierWatcher.
Require an active graphical login, a running user service and tray
registration on both boots. Confirm that quitting the desktop leaves
the same daemon running and that it completes another sync. Verify that
the guest kernel boot ID changes, the first download survives and the
same profile picks up a new revision.

Keep this opt-in outside routine CI. Never reboot the host or modify
its login, account, systemd or display settings.
