# Optional file manager packages

[Spec 51](../spec/000051-file-managers-design.md) extends [the Linux packaging decision](0032-linux-install.md) with separate Debian add-ons. Keep the desktop package independent of both file managers. Build the [Nautilus provider](https://gnome.pages.gitlab.gnome.org/nautilus-python/nautilus-python/) in Python and the [Dolphin overlay](https://api.kde.org/koverlayiconplugin.html) and [menu](https://api.kde.org/kabstractfileitemactionplugin.html) with Qt and KIO 6. The native adapters batch icon requests asynchronously. The synchronous Dolphin menu lookup has a short timeout.

Use a short-lived Go process and private pipes so no background service or public socket is required. Resolve only configured desktop accounts. Validate the registered profile, root, token path and destination against atomically published state. Do not acquire a sync writer lease or hash file contents while browsing. A healthy daemon observation plus a tracked entry with matching metadata is an estimate. Unavailable or failed sessions must not report green.

Recheck the path, account number and connection fingerprint on action. Open the existing desktop status interface or request a normal account-wide sync through the existing service ownership checks. Recheck the connection under the setup lock before changing the request counter. A disconnected account or stale menu cannot authorize writes to its replacement.

## Additional distributions

[Issue 83](https://github.com/torfstack/grove/issues/83) keeps the helper and adapters in three version-matched packages on Ubuntu 24.04, Fedora 45 and Arch Linux. Build against the distribution's Dolphin ABI. Ubuntu 24.04 uses KF5 and Qt 5, with the overlay interface in KIOWidgets. Fedora and Arch use KF6 and Qt 6 with different plugin roots. Keep these local builds separate from the desktop release workflow.
