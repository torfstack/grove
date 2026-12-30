# Restart active desktop services on Linux development builds

The user requested automatic restart after rebuilding Grove. The running process retains the old executable when the build replaces it. [Desktop ownership verification](0017-linux-desktop-setup.md) correctly rejects the resulting mismatch.

The native Linux build stages the daemon and, when requested, the desktop executable. Before publishing the daemon it verifies active desktop services for this checkout using the existing unit, configuration, executable, arguments and profile lease checks. It holds each account’s setup and settings locks through replacement and restart. A busy account delays the whole replacement for up to five minutes. Earlier locks are released between attempts.

The build uses systemd’s `try-restart` for verified active instances, checks ownership again, and reports any failure. A failed restart on one account does not prevent the other restart. Settings and login enablement remain on disk. A stopped service stays stopped. After publication the new executable remains installed even if a restart fails. Recovery uses the affected service’s normal start or restart procedure.

This decision covers native Linux development builds in the user’s current XDG environment. Direct Go builds, package installation and cross-compilation do not manage user services.
