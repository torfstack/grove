"""Check real windows with disposable homes and no Google authorization."""

from contextlib import ExitStack
import os
from pathlib import Path
import plistlib
import shutil
import subprocess
import sys
import tempfile
import time
import uuid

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
    accounts = [1, 2] if build == "companion" and not finder else [1]
    windows = []
    with ExitStack() as stack:
        for number in accounts:
            args = [executable, "--smoke", "--account", str(number)]
            output = home / f"window-{number}.log"
            log = stack.enter_context(output.open("w"))
            app = stack.enter_context(subprocess.Popen(args, env=env, stdout=log))
            stack.callback(app.kill)
            windows.append((app, args, output))
            if build == "companion":
                deadline = time.monotonic() + 30
                while "Grove window hidden" not in output.read_text().splitlines():
                    if app.poll() is not None or time.monotonic() >= deadline:
                        raise SystemExit(f"Account {number} did not keep its own window")
                    time.sleep(0.1)
        for app, args, output in reversed(windows):
            if build == "companion":
                if app.poll() is not None:
                    raise SystemExit("Another account closed this window")
                if finder:
                    subprocess.run(
                        ["/usr/bin/open", "--env", f"HOME={home}", "-a", str(bundle), "--args", "--smoke"],
                        env=env, check=True, timeout=15,
                    )
                else:
                    subprocess.run(args, env=env, check=True, timeout=15)
            if app.wait(timeout=30) or "Grove setup ready" not in output.read_text().splitlines():
                raise SystemExit("Companion did not complete its window checks")
            if build == "companion":
                source = "LaunchServices" if finder else "second launch"
                if f"Reopened via {source}" not in output.read_text().splitlines():
                    raise SystemExit(f"Missing reopen via {source}")
                print(f"Account {args[-1]} reopened via {source}")


with tempfile.TemporaryDirectory() as home:
    check_window(Path(home).resolve())
if build == "companion":
    with tempfile.TemporaryDirectory() as home:
        check_window(Path(home).resolve(), finder=True)
print("Grove setup ready")
