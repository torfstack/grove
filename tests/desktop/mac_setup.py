"""Load the real setup window without using a saved account or authorizing Google."""

import os
from pathlib import Path
import subprocess
import tempfile
import sys

build = sys.argv[1] if len(sys.argv) > 1 else 'setup'

with tempfile.TemporaryDirectory() as home:
    result = subprocess.run(
        [f"bin/{build}/Grove.app/Contents/MacOS/grove-desktop", "--smoke"],
        env=dict(os.environ, HOME=str(Path(home).resolve()), GROVE_GOOGLE_CLIENT_FILE=""),
        stdout=subprocess.PIPE,
        text=True,
        check=True,
        timeout=30,
    )
if "Grove setup ready" not in result.stdout.splitlines():
    raise SystemExit("Companion closed before showing Google sign-in")
print("Grove setup ready")
