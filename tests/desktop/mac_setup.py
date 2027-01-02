"""Check the real window with a disposable home and no Google authorization."""

import os
from pathlib import Path
import plistlib
import shutil
import subprocess
import uuid
import sys
import tempfile
import time

build = sys.argv[1] if len(sys.argv) > 1 else "setup"
binary = f"bin/{build}/Grove.app/Contents/MacOS/grove-desktop"


def check_window(home, finder=False):
    executable = binary
    if finder:
        bundle = home / "Grove.app"
        shutil.copytree("bin/companion/Grove.app", bundle)
        plist = bundle / "Contents/Info.plist"
        info = plistlib.loads(plist.read_bytes())
        info["CFBundleIdentifier"] = "com.torfstack.grove.test-" + uuid.uuid4().hex
        plist.write_bytes(plistlib.dumps(info))
        executable = str(bundle / "Contents/MacOS/grove-desktop")
    env = dict(os.environ, HOME=str(home), GROVE_GOOGLE_CLIENT_FILE="")
    output = home / "window.log"
    with output.open("w") as log, subprocess.Popen(
        [executable, "--smoke"], env=env, stdout=log
    ) as app:
        try:
            if build == "companion":
                deadline = time.monotonic() + 30
                while "Grove window hidden" not in output.read_text().splitlines():
                    if app.poll() is not None or time.monotonic() >= deadline:
                        raise SystemExit("Closing the window did not keep the Companion running")
                    time.sleep(0.1)
                if finder:
                    subprocess.run(
                        ["/usr/bin/open", "--env", f"HOME={home}", "-a", str(bundle), "--args", "--smoke"],
                        env=env, check=True, timeout=15,
                    )
                else:
                    subprocess.run([executable, "--smoke"], env=env, check=True, timeout=15)
            if app.wait(timeout=30) or "Grove setup ready" not in output.read_text().splitlines():
                raise SystemExit("Companion did not complete its window checks")
            if build == "companion":
                source = "LaunchServices" if finder else "second launch"
                if f"Reopened via {source}" not in output.read_text().splitlines():
                    raise SystemExit(f"Missing reopen via {source}")
                print(f"Reopened via {source}")
        finally:
            if app.poll() is None:
                app.kill()


with tempfile.TemporaryDirectory() as home:
    check_window(Path(home).resolve())
if build == "companion":
    with tempfile.TemporaryDirectory() as home:
        check_window(Path(home).resolve(), finder=True)
print("Grove setup ready")
