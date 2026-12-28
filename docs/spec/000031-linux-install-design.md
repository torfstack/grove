# Linux desktop installation

[GROV-3](https://torfstack.atlassian.net/browse/GROV-3) lets a Linux user
launch Grove and update the installation outside a checkout.

Build a local package on the target distribution. Ship the CLI, daemon,
desktop and optional standalone tray together. Keep the daemon and desktop
adjacent for activation and notification actions. Expose Grove through the
applications menu and install its icon and the existing systemd user
template. Installation must leave service activation to the user.

Use stable paths across Debian, Ubuntu, Fedora and Arch. Keep the
user-owned desktop unit and its login preference separate from vendor
files. Preserve XDG configuration, credentials, sync state and destinations
on upgrade and removal. Document how to stop old processes, reload the user
manager and resume. Do not adopt units pointing to development binaries.

Verify the package inventory, launcher, executable paths and template.
Exercise a version change and removal with disposable user files. Cover
service and tray lifecycle separately from package extraction. Publishing,
repository signing and migration of source-based setups are out of scope.
