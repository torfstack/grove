#!/bin/bash
set -euo pipefail
test -f /.dockerenv
cd /guest
case "$1" in GNOME|KDE) ;; *) exit 2 ;; esac
mkdir fixture
cp /fixture/{grove-desktop,groved,drive.test} fixture/
cp /source/session.sh fixture/
: > etc/machine-id
echo grove-wayland > etc/hostname
echo '127.0.0.1 localhost grove-wayland' > etc/hosts
echo '/dev/vda / ext4 defaults 0 1' > etc/fstab
cat > etc/systemd/system/wayland-test.service <<END
[Unit]
After=dbus.service systemd-user-sessions.service
[Service]
Type=oneshot
TimeoutStartSec=480
TimeoutStopSec=10
ExecStart=/bin/bash -ec 'install -d -o tester -m700 /run/tester /run/grove-fixture; exec runuser -u tester -- env HOME=/home/grovefixture XDG_RUNTIME_DIR=/run/tester LIBGL_ALWAYS_SOFTWARE=1 dbus-run-session -- bash /fixture/session.sh $1'
ExecStopPost=/usr/bin/systemctl --no-block poweroff
StandardOutput=tty
StandardError=tty
TTYPath=/dev/ttyS0
END
mkdir -p etc/systemd/system/multi-user.target.wants
ln -s ../wayland-test.service etc/systemd/system/multi-user.target.wants/
ln -sf /usr/lib/systemd/system/multi-user.target etc/systemd/system/default.target
truncate -s 6G /disk
mkfs.ext4 -q -F -d /guest /disk
exec timeout 650 qemu-system-x86_64 -accel tcg -cpu max -smp 3 -m 3072 \
    -nic none -display none -serial stdio -monitor none -vga none \
    -kernel boot/vmlinuz-* -initrd boot/initrd.img-* \
    -append 'root=/dev/vda rw console=ttyS0 quiet systemd.mask=serial-getty@ttyS0.service systemd.show_status=error' \
    -drive file=/disk,format=raw,if=virtio
