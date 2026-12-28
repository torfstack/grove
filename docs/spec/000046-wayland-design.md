# Wayland session acceptance

[GROV-40](https://torfstack.atlassian.net/browse/GROV-40) covers native Wayland startup, repeat status launch, notification receipt and independent background sync in disposable GNOME and Plasma sessions. GNOME without extensions must keep a usable window when there is no tray host. Plasma must register Grove's own StatusNotifierItem.

Use synthetic data and separate offline guests. Keep WebKit sandboxing enabled. A compositor protocol trace and D-Bus acknowledgements establish integration, leaving physical rendering, focus and pointer interaction for manual acceptance.
