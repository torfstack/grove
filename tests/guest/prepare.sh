#!/bin/bash
set -eu
test -f /.dockerenv
test -f /fixture/drive.test || test -f /fixture/pkg/usr/bin/groved
cd /guest
chroot . useradd -m -s /bin/bash grovefixture
test "$(chroot . id -u grovefixture)" = 1000
: > etc/machine-id
echo grove-guest > etc/hostname
echo '127.0.0.1 localhost grove-guest' > etc/hosts
echo '/dev/vda / ext4 defaults 0 1' > etc/fstab
if test -d /fixture/pkg; then
    cp -a /fixture/pkg/usr/. usr/
    cp /fixture/drive.py usr/local/bin/
else
    cp /fixture/{groved,grove-desktop,drive.test,watcher.test} usr/bin/
fi
cp /fixture/{check.sh,session.sh} usr/local/bin/
chmod 755 usr/local/bin/{check.sh,session.sh}
cat > etc/X11/xorg.conf <<'END'
Section "Device"
 Identifier "dummy"
 Driver "dummy"
 VideoRam 16384
EndSection
Section "Screen"
 Identifier "screen"
 Device "dummy"
 DefaultDepth 24
 SubSection "Display"
 Depth 24
 Modes "1024x768"
 EndSubSection
EndSection
END
cat > etc/lightdm/lightdm.conf <<'END'
[LightDM]
logind-check-graphical=false
[Seat:*]
autologin-user=grovefixture
autologin-user-timeout=0
autologin-session=grove
user-session=grove
xserver-command=X -nolisten tcp
session-wrapper=/etc/X11/Xsession
END
cat > usr/share/xsessions/grove.desktop <<'END'
[Desktop Entry]
Name=Grove Test
Type=Application
Exec=/usr/local/bin/session.sh
END
cat > etc/systemd/system/fixture.service <<'END'
[Unit]
Before=systemd-user-sessions.service lightdm.service
After=local-fs.target
[Service]
User=grovefixture
RuntimeDirectory=grove-fixture
Environment=GROVE_GUEST_TEST=1
ExecStart=/usr/bin/drive.test -test.run=^TestBootDrive$ -test.timeout=0
ExecStartPost=/bin/bash -c 'until test -e /run/grove-fixture/ready; do sleep 0.2; done'
[Install]
WantedBy=multi-user.target
END
cat > etc/systemd/system/check.service <<'END'
[Unit]
After=lightdm.service fixture.service
[Service]
Type=oneshot
TimeoutStartSec=300
ExecStart=/usr/local/bin/check.sh
StandardOutput=tty
StandardError=tty
TTYPath=/dev/ttyS0
[Install]
WantedBy=graphical.target
END
ln -sf /usr/lib/systemd/system/lightdm.service etc/systemd/system/display-manager.service
ln -sf /usr/lib/systemd/system/graphical.target etc/systemd/system/default.target
mkdir -p etc/systemd/system/{multi-user,graphical}.target.wants
ln -s ../fixture.service etc/systemd/system/multi-user.target.wants/
ln -s ../check.service etc/systemd/system/graphical.target.wants/
if test -d /fixture/pkg; then
    sed -i 's|^ExecStart=.*|ExecStart=/usr/bin/python3 /usr/local/bin/drive.py|' etc/systemd/system/fixture.service
else
c=home/grovefixture/.config
mkdir -p "$c"/{autostart,grove/desktop,grove/daemons,systemd/user/default.target.wants}
cat > "$c/autostart/grove.desktop" <<'END'
[Desktop Entry]
Name=Grove
Type=Application
Exec=/usr/bin/grove-desktop --tray-only
END
base=/home/grovefixture/run
echo "{\"Version\":2,\"Prepared\":true,\"Complete\":true,\"ProfileDir\":\"$base/profile\",\"RegistryDir\":\"$base/registry\",\"Request\":{\"RootID\":\"root\",\"Destination\":\"$base/local\",\"AtLogin\":true}}" > "$c/grove/desktop/setup.json"
echo "{\"version\":1,\"profile_dir\":\"$base/profile\",\"registry_dir\":\"$base/registry\",\"desktop\":true,\"mode\":\"download\",\"interval\":\"5s\"}" > "$c/grove/daemons/desktop.json"
sed 's|^ExecStart=.*|ExecStart=:"/usr/bin/groved" --config "/home/grovefixture/.config/grove/daemons/desktop.json"|' /fixture/groved@.service > "$c/systemd/user/groved@desktop.service"
ln -s ../groved@desktop.service "$c/systemd/user/default.target.wants/"
chown -R 1000:1000 "$c"
chmod -R go-rwx "$c"
fi
truncate -s 3G /disk
mkfs.ext4 -q -F -d /guest /disk
exec timeout 750 qemu-system-x86_64 -accel tcg -cpu max -smp 2 -m 2048 \
    -nic none -display none -serial stdio -monitor none -vga none \
    -kernel boot/vmlinuz-* -initrd boot/initrd.img-* \
    -append 'root=/dev/vda rw console=ttyS0 quiet systemd.mask=serial-getty@ttyS0.service systemd.show_status=error grove.fixture=1' \
    -drive file=/disk,format=raw,if=virtio
