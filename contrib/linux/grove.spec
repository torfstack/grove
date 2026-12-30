%global debug_package %{nil}
Name: grove
Version: %{grove_version}
Release: 1%{?dist}
Summary: Google Drive sync client with desktop, tray and user daemon
License: LicenseRef-Grove
Requires: xdg-utils

%description
Grove syncs files with Google Drive using a shared CLI and desktop engine.

%install
mkdir -p "%{buildroot}"
cp -a "$GROVE_STAGE/usr" "%{buildroot}/"

%files
/usr/bin/grove
/usr/bin/groved
/usr/bin/grove-desktop
/usr/bin/grove-tray
/usr/lib/systemd/user/groved@.service
/usr/share/applications/org.grove.Desktop.desktop
/usr/share/icons/hicolor/scalable/apps/org.grove.Desktop.svg
/usr/share/icons/hicolor/scalable/status/grove-*.svg
/usr/share/icons/hicolor/symbolic/status/grove-*-symbolic.svg
/usr/share/grove
/usr/share/licenses/grove
