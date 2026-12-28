FROM debian:13-slim
RUN apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
    ca-certificates build-essential cmake extra-cmake-modules libkf6kio-dev qt6-base-dev \
    nautilus python3-nautilus dolphin dbus-x11 xvfb xauth xdotool fonts-dejavu-core breeze-icon-theme adwaita-icon-theme \
    && useradd -m tester
RUN apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
    libwebkitgtk-6.0-4 xdg-utils python3-pil scrot openbox gtk-update-icon-cache procps
RUN apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends librsvg2-common kde-style-breeze plasma-integration
RUN apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends libkf6iconthemes-bin qt6-svg-dev
RUN apt-get update && apt-get install -y --no-install-recommends qt6-svg-plugins
