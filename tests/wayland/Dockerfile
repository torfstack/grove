FROM grove-release-debian AS guest
RUN apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
    gnome-shell kwin-wayland plasma-workspace plasma-desktop dbus-x11 libgl1-mesa-dri \
    wayland-utils fonts-dejavu-core procps python3 linux-image-cloud-amd64 \
    initramfs-tools systemd-sysv libpam-systemd dbus-user-session && \
    useradd -m -d /home/grovefixture tester && rm -rf /var/lib/apt/lists/*
RUN apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends plasma-pa && rm -rf /var/lib/apt/lists/*
FROM debian:13-slim
RUN apt-get update && apt-get install -y --no-install-recommends qemu-system-x86 seabios e2fsprogs
COPY --from=guest / /guest/
