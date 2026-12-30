FROM grove-release-ubuntu AS ubuntu
RUN apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
    cmake extra-cmake-modules qtbase5-dev libkf5kio-dev libqt5svg5 dolphin nautilus python3-nautilus librsvg2-common
RUN DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
    dbus-x11 xvfb xauth xdotool fonts-dejavu-core breeze-icon-theme adwaita-icon-theme \
    python3-pil scrot openbox gtk-update-icon-cache procps kde-style-breeze plasma-integration
FROM grove-release-fedora AS fedora
RUN dnf install -y cmake extra-cmake-modules qt6-qtbase-devel kf6-kio-devel qt6-qtsvg nautilus nautilus-python dolphin librsvg2
RUN dnf install -y dbus-x11 xorg-x11-server-Xvfb xorg-x11-xauth xdotool dejavu-sans-fonts \
    breeze-icon-theme adwaita-icon-theme python3-pillow scrot openbox gtk-update-icon-cache procps-ng plasma-integration
FROM grove-release-arch AS arch
RUN pacman -Syu --noconfirm --needed cmake extra-cmake-modules kio qt6-svg nautilus nautilus-python dolphin librsvg && useradd -m builder
RUN pacman -S --noconfirm --needed dbus xorg-server-xvfb xorg-xauth xdotool ttf-dejavu \
    breeze-icons adwaita-icon-theme python-pillow scrot openbox gtk-update-icon-cache procps-ng plasma-integration
