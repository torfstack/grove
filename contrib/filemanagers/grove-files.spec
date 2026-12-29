%global debug_package %{nil}
Name: grove-files
Version: %{grove_version}
Release: 1%{?dist}
Summary: Grove file manager helper and emblems
License: LicenseRef-Grove
Requires: grove = %{version}-%{release}

%description
Resolve local sync status and request actions for registered accounts.

%package -n grove-nautilus
Summary: Grove integration for Nautilus
Requires: grove-files = %{version}-%{release}, nautilus, nautilus-python >= 4, librsvg2

%description -n grove-nautilus
Show Grove emblems and actions in Nautilus.

%package -n grove-dolphin
Summary: Grove integration for Dolphin
Requires: grove-files = %{version}-%{release}, dolphin, qt6-qtsvg

%description -n grove-dolphin
Show Grove emblems and actions in Dolphin.

%install
for part in files nautilus dolphin; do
    cp -a "$GROVE_STAGE/$part/usr" "%{buildroot}/"
done

%files
/usr/lib/grove
/usr/share/icons/hicolor/scalable/emblems/*.svg

%files -n grove-nautilus
/usr/share/nautilus-python/extensions/*

%files -n grove-dolphin
%{_libdir}/qt6/plugins/kf6/*/*.so
