FROM grove-release-ubuntu AS ubuntu
RUN apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
    cmake extra-cmake-modules qtbase5-dev libkf5kio-dev libqt5svg5 dolphin nautilus python3-nautilus librsvg2-common
FROM grove-release-fedora AS fedora
RUN dnf install -y cmake extra-cmake-modules qt6-qtbase-devel kf6-kio-devel qt6-qtsvg nautilus nautilus-python dolphin librsvg2
FROM grove-release-arch AS arch
RUN pacman -Syu --noconfirm --needed cmake extra-cmake-modules kio qt6-svg nautilus nautilus-python dolphin librsvg && useradd -m builder
