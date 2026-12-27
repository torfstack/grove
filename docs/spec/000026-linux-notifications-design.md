# Linux sync notifications

[GROV-16](https://torfstack.atlassian.net/browse/GROV-16) covers alerts for desktop-managed background attempts, including while the desktop window and tray have exited. Report sync failure, Google authorization problems and unresolved conflicts. Ignore lock contention, shutdown and cancellation. The daemon knows only that a problem cleared after observing a successful attempt or refreshed conflict list.

Use fixed messages. No local or Drive paths, provider IDs, tokens, file contents or error strings enter a notification. Coalesce consecutive failures of the same kind and group unresolved conflicts. Alert again after an observed resolution or when a new conflict appears. Preserve conflict state through temporary inspection failures.

Offer Open Grove on servers advertising actions. Accept only current notification IDs and the owning D-Bus service. Show status and its recovery guidance. Continue syncing without a notification server, window, session bus or graphical environment.
