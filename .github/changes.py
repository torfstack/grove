"""Report whether every path in a GitHub PR or branch push ends in .md."""

import json
import re
import subprocess
import sys


def git(*args):
    return subprocess.check_output(["git", *args], stderr=subprocess.DEVNULL)


def markdown_only(event, payload):
    if event == "pull_request":
        pr = payload["pull_request"]
        base, head = pr["base"]["sha"], pr["head"]["sha"]
    elif event == "push":
        base, head = payload["before"], payload["after"]
    else:
        return False

    if not all(re.fullmatch(r"[0-9a-f]{40}", sha) for sha in (base, head)):
        return False
    if event == "pull_request":
        bases = git("merge-base", "--all", base, head).splitlines()
        if len(bases) != 1:
            return False
        base = bases[0].decode()

    # Count both sides of renames and preserve newlines in filenames.
    diff = git("diff", "--no-renames", "--ignore-submodules=none",
               "--name-only", "-z", base, head, "--")
    return bool(diff) and all(path.endswith(b".md") for path in diff[:-1].split(b"\0"))


if __name__ == "__main__":
    try:
        skip = markdown_only(sys.argv[1], json.load(sys.stdin))
    except (KeyError, TypeError, ValueError, OSError, subprocess.CalledProcessError):
        print("Cannot determine changed paths. Running checks.", file=sys.stderr)
        skip = False
    print(f"markdown={str(skip).lower()}")
