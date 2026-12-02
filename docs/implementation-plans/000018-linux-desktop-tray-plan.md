# Linux Desktop Tray Implementation Plan

[Spec 000018](../spec/000018-linux-desktop-tray-design.md). Baseline `0424f55`.

1. Extend the shared tray coordinator with optional Open Grove and Quit Grove
   callbacks. In the Linux transport, observe host readiness after registration,
   reset it on watcher loss, and retain the existing registration retry.
   Test in a private D-Bus session and verify window actions issue no service jobs.
2. Connect those actions to a profile-scoped Wails instance. Read the prepared
   profile after setup or on launch. Buffer activation until the native window
   is ready. Hide on close only while the host is usable. Test initial launch
   mode, readiness and cancellation.
3. Exercise the app in isolated Sway and Waybar with disposable offline state.
   Verify close-to-tray, Open Grove, Quit Grove, duplicate normal and tray-only
   launches, watcher restart, no host, and standalone ownership. Verify
   stopped-state visibility and sync independence.
4. Document Sway autostart and run pinned fmt, lint, test, test-race, tagged
   desktop tests, and native build. Record verification in status.
