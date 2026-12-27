# Linux notification ownership

The desktop-managed daemon owns notification delivery because the window and tray can both exit while sync continues. The tray remains a separate presentation. Standalone daemon configurations do not publish problems.

Use an asynchronous worker and keep only the latest snapshot. The worker receives generation numbers and an authorization flag. Conflict identities stay in the daemon. A new generation distinguishes recurrence even when the worker misses a brief healthy state. Deduplication lasts for the daemon session. A restarted notification server may show active issues again.

Use the Freedesktop notification service on the user bus. Actions open the sibling desktop executable through a transient systemd user unit so stopping the sync service cannot terminate the window. Notification availability and action success never determine the outcome of an attempt.
