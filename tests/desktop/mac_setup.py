"""Check real windows with disposable homes and no Google authorization."""

from contextlib import ExitStack
import os
from pathlib import Path
import plistlib
import re
import shlex
import shutil
import subprocess
import sys
import tempfile
import time
import uuid

build = sys.argv[1] if len(sys.argv) > 1 else "setup"
binary = f"bin/{build}/Grove.app/Contents/MacOS/grove-desktop"


def check_companion_build():
    contents = Path(binary).parents[1]
    alerts = contents / "Helpers/Grove Alerts.app"
    subprocess.run(["codesign", "--verify", "--strict", alerts], check=True)
    target = plistlib.loads((contents / "Info.plist").read_bytes())["LSMinimumSystemVersion"]
    for executable in (Path(binary), contents / "Helpers/groved", alerts / "Contents/MacOS/grove-alerts"):
        commands = subprocess.check_output(["otool", "-l", executable], text=True)
        versions = re.findall(r"^\s*minos\s+(\S+)", commands, re.MULTILINE)
        if not versions or any(version != target for version in versions):
            raise RuntimeError(f"{executable.name} targets {versions}, expected macOS {target}")


if build == "companion":
    check_companion_build()


def check_window(home, finder=False, alerts=False):
    executable = binary
    if finder or alerts:
        bundle = home / "Grove.app"
        shutil.copytree("bin/companion/Grove.app", bundle)
        plist = bundle / "Contents/Info.plist"
        info = plistlib.loads(plist.read_bytes())
        info["CFBundleIdentifier"] = "com.torfstack.grove.test-" + uuid.uuid4().hex
        plist.write_bytes(plistlib.dumps(info))
        executable = str(bundle / "Contents/MacOS/grove-desktop")
    env = dict(os.environ, HOME=str(home), GROVE_GOOGLE_CLIENT_FILE="")
    if alerts:
        helper = bundle / "Contents/Helpers/Grove Alerts.app/Contents/MacOS/grove-alerts"
        helper_plist = helper.parents[1] / "Info.plist"
        helper_info = plistlib.loads(helper_plist.read_bytes())
        helper_info["CFBundleIdentifier"] = info["CFBundleIdentifier"] + ".alerts"
        helper_plist.write_bytes(plistlib.dumps(helper_info))
        subprocess.run(["go", "build", "-tags", "grove_alert_fixture", "-o", str(helper), "./cmd/grove-alerts"],
                       check=True, timeout=90)
        denied = subprocess.run([helper, "1.failure", "failure"], env=env, timeout=15)
        if denied.returncode != 1:
            raise SystemExit("Unexpected permission denial result")
        # Give LaunchServices launches the same disposable home as the waiting windows.
        wrapper = Path(executable)
        executable = str(wrapper.with_name("smoke-desktop"))
        wrapper.rename(executable)
        wrapper.write_text(f'#!/bin/sh\nexport HOME={shlex.quote(str(home))}\nexec {shlex.quote(executable)} --smoke "$@"\n')
        wrapper.chmod(0o700)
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
                if alerts:
                    identifier = "2.conflicts" if args[-1] == "2" else "1.failure"
                    # One click arrives while the helper handles another account's denied alert.
                    pending = ["1.failure", "failure"] if args[-1] == "2" else []
                    result = subprocess.run([helper, *pending], env=dict(env, GROVE_TEST_CLICK=identifier), timeout=15)
                    if result.returncode != (1 if pending else 0):
                        raise SystemExit("Notification click changed the delivery result")
                elif finder:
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
                route = "notification" if alerts else source
                print(f"Account {args[-1]} reopened via {route}")


with tempfile.TemporaryDirectory() as home:
    check_window(Path(home).resolve())
if build == "companion":
    with tempfile.TemporaryDirectory() as home:
        check_window(Path(home).resolve(), finder=True)
    with tempfile.TemporaryDirectory() as home:
        check_window(Path(home).resolve(), alerts=True)
print("Grove setup ready")
