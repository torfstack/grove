"""Exercise the actual Wails window in a graphical Mac session."""

import subprocess

result = subprocess.run(
    ["bin/preview/Grove.app/Contents/MacOS/grove-preview", "--smoke"],
    stdout=subprocess.PIPE,
    text=True,
    check=True,
    timeout=30,
)
if "Grove preview navigation passed" not in result.stdout.splitlines():
    raise SystemExit("Preview closed before navigation completed")
print("Grove preview navigation passed")
