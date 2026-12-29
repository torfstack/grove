"""Measure the working tree and compare with a clean archive of the base."""
import argparse
from contextlib import contextmanager
import html
import os
from pathlib import Path
import re
import subprocess
import tarfile
import tempfile


MODULE = "github.com/torfstack/grove/"
BLOCK = re.compile(re.escape(MODULE) + r"([\w./-]+)/[\w.-]+\.go:\d+\.\d+,\d+\.\d+ (\d+) (\d+)")


def coverage(profile):
    lines = profile.read_text().splitlines()
    if not lines or lines[0] != "mode: set":
        raise ValueError("expected a Go set coverage profile")
    totals = {}
    for line in lines[1:]:
        match = BLOCK.fullmatch(line)
        if not match or match[3] not in ("0", "1"):
            raise ValueError("invalid coverage block")
        size = int(match[2])
        for key in (match[1], "Total"):
            hit, count = totals.get(key, (0, 0))
            totals[key] = hit + size * int(match[3]), count + size
    if not totals.get("Total", (0, 0))[1]:
        raise ValueError("no instrumented statements")
    return totals


def measure(root, profile, desktop):
    profile.unlink(missing_ok=True)
    targets = ["-tags", "grove_desktop", "./cmd/grove-desktop", "./internal/desktop"] if desktop else ["./..."]
    subprocess.run(["go", "test", "-covermode=set", "-coverprofile=" + str(profile.resolve()), *targets],
                   cwd=root, check=True, env={**os.environ, "GROVE_LIVE_TEST": "0"})
    return coverage(profile)


def summary(current, base, label):
    rows = [f"### {label} statement coverage", "", "| Package | Covered | Change vs base |",
            "| --- | ---: | ---: |"]
    for package, (hit, total) in sorted(current.items()):
        before, count = base.get(package, (0, 0))
        rate = 100 * hit / total if total else None
        change = f"{rate - 100 * before / count:+.1f} pp" if count and total else "n/a"
        display = f"{rate:.1f}%" if total else "n/a"
        rows.append(f"| {package} | {display} | {change} |")
    return "\n".join(rows)


def uncovered(profile):
    output = subprocess.check_output(["go", "tool", "cover", "-func=" + str(profile)], text=True)
    rows = [line.removeprefix(MODULE) for line in output.splitlines()
            if line.startswith(MODULE) and line.split()[-1] == "0.0%"]
    return ("<details><summary>Functions with no covered statements</summary>\n\n<pre>" +
            html.escape("\n".join(rows) or "None") + "</pre>\n</details>")


def publish(report):
    print(report)
    if path := os.environ.get("GITHUB_STEP_SUMMARY"):
        with open(path, "a") as out:
            print(report, file=out)


@contextmanager
def archive(revision):
    with tempfile.TemporaryDirectory() as tmp:
        root = Path(tmp)
        with tempfile.TemporaryFile() as data:
            subprocess.run(["git", "archive", revision], stdout=data, check=True)
            data.seek(0)
            with tarfile.open(fileobj=data) as files:
                files.extractall(root, filter="data")
        yield root


def report_coverage(desktop, base):
    previous = {}
    if base:
        with archive(base) as root:
            previous = measure(root, root / "base.out", desktop)
    profile = Path("coverage-desktop.out" if desktop else "coverage.out")
    current = measure(Path("."), profile, desktop)
    label = "Tagged desktop packages" if desktop else "Default offline"
    publish(summary(current, previous, label) + "\n\n" + uncovered(profile) + "\n")


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--desktop", action="store_true")
    parser.add_argument("--metrics", action="store_true")
    args = parser.parse_args()
    base = os.environ.get("GROVE_QUALITY_BASE", "")
    if base and not re.fullmatch("[0-9a-f]{40}", base):
        parser.error("GROVE_QUALITY_BASE must be a full commit SHA")
    if base == "0" * 40:
        base = ""
    if args.metrics:
        if not base:
            base = subprocess.check_output(["git", "merge-base", "HEAD", "origin/main"], text=True).strip()
        with archive(base) as root:
            run = subprocess.run(["go", "run", "./.github/metrics", str(root),
                                  "grove_desktop" if args.desktop else ""],
                                 stdout=subprocess.PIPE, text=True)
            publish(run.stdout)
            run.check_returncode()
    else:
        report_coverage(args.desktop, base)


if __name__ == "__main__":
    main()
