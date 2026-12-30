import platform
import sys
from collections import Counter
from PIL import Image

manager, phase, screenshot = sys.argv[1:]
# Ubuntu 24.04 Nautilus renders the original SVG colors at full opacity.
colors = ["c32745", "58566b", "1558b5", "15804a", "ad5604"]
if manager == "nautilus" and platform.freedesktop_os_release()["ID"] != "ubuntu":
    colors = ["de8899", "a3a2ae", "7fa3d6", "7fb99c", "d2a275"]
counts = Counter(Image.open(screenshot).convert("RGB").getdata())
for i, color in enumerate(colors):
    expected = tuple(bytes.fromhex(color))
    found = sum(n for rgb, n in counts.items()
                if max(abs(a - b) for a, b in zip(rgb, expected)) <= 3)
    visible = i in ([0, 1, 2, 3] if phase == "online" else [0, 1, 4])
    if (found >= 40) != visible:
        sys.exit(f"{manager} {phase} unexpected emblem {color}, {found} pixels")
print(manager, phase, "emblems PASS")
