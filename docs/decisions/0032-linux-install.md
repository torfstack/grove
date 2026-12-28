# Package the Linux commands together

[GROV-3](../spec/000031-linux-install-design.md) uses one locally built
package per target system. A single transaction updates the desktop and
daemon at stable sibling paths under `/usr/bin`. A developer checkout,
mise and the Go toolchain are unnecessary at runtime.

Install the unchanged template in `/usr/lib/systemd/user`. The desktop
still creates its private instance after ownership checks as described in
[decision 17](0017-linux-desktop-setup.md). The package owns no home
directory files. Only the user controls when to stop sync and whether to
enable it at login. There are no package hooks that iterate over users,
modify profile files or change a running sync.

Build on each target because the graphical client links native libraries.
These are local pre-release builds. Public distribution requires separate
license, signing and repository decisions.
