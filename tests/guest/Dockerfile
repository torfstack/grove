FROM debian:13-slim AS guest
RUN apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
    linux-image-cloud-amd64 initramfs-tools systemd-sysv libpam-systemd dbus-user-session \
    lightdm xserver-xorg-core xserver-xorg-video-dummy xauth openbox dex x11-utils \
    libgtk-4-1 libwebkitgtk-6.0-4 fonts-dejavu-core procps python3 && \
    rm -rf /var/lib/apt/lists/* && ls -l /boot
FROM debian:13-slim
RUN apt-get update && apt-get install -y --no-install-recommends qemu-system-x86 seabios e2fsprogs
COPY --from=guest / /guest/
