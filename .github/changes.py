"""Classify changed paths for GitHub Actions."""

import json
import re
import subprocess
import sys


def git(*args):
    return subprocess.check_output(["git", *args], stderr=subprocess.DEVNULL)


def changed_paths(event, payload):
    if event == "pull_request":
        pr = payload["pull_request"]
        base, head = pr["base"]["sha"], pr["head"]["sha"]
    elif event == "push":
        base, head = payload["before"], payload["after"]
    else:
        return []

    if not all(re.fullmatch(r"[0-9a-f]{40}", sha) for sha in (base, head)):
        return []
    if event == "pull_request":
        bases = git("merge-base", "--all", base, head).splitlines()
        if len(bases) != 1:
            return []
        base = bases[0].decode()

    # Count both sides of renames and preserve newlines in filenames.
    diff = git("diff", "--no-renames", "--ignore-submodules=none",
               "--name-only", "-z", base, head, "--")
    return diff[:-1].split(b"\0") if diff else []


if __name__ == "__main__":
    try:
        paths = changed_paths(sys.argv[1], json.load(sys.stdin))
    except (KeyError, TypeError, ValueError, OSError, subprocess.CalledProcessError):
        print("Cannot determine changed paths. Running checks.", file=sys.stderr)
        paths = []
    markdown = bool(paths) and all(path.endswith(b".md") for path in paths)
    workflows = not paths or any(
        path.startswith(b".github/") or path == b"mise.toml" for path in paths
    )
    print(f"markdown={str(markdown).lower()}")
    print(f"workflows={str(workflows).lower()}")
