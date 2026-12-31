"""Run the synthetic Wails fixture in a fresh Chromium profile per viewport."""

import argparse
import os
import shutil
import struct
import subprocess
import tempfile
import threading
import zlib
from functools import partial
from http.server import SimpleHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path


def check(port, width, height, profile, *flags, screenshot=False):
    size = "460,560" if screenshot else "1024,1100"
    result = subprocess.run(
        [
            "chromium", "--headless", "--no-first-run", "--disable-background-networking",
            f"--user-data-dir={profile}", f"--window-size={size}",
            "--virtual-time-budget=10000", "--dump-dom", *flags,
            f"http://127.0.0.1:{port}/{profile.name}.html",
        ],
        env=dict(os.environ, TZ="UTC", LANG="en_US.UTF-8") if screenshot else None,
        capture_output=True, text=True, timeout=45,
    )
    if result.returncode or "<title>PASS</title>" not in result.stdout:
        raise SystemExit(f"Desktop fixture failed at {width} × {height}\n{result.stderr[-1500:]}\n{result.stdout[-1500:]}")
    print(f"PASS at {width} × {height}", *flags)


def frame(root, name, width, height, query):
    # Chromium clamps top-level windows to a minimum width.
    (root / f"{name}.html").write_text(f"""
        <style>body {{ margin: 0 }} iframe {{ display: block; border: 0 }}</style>
        <link rel="icon" href="data:,">
        <iframe width="{width}" height="{height}" src="/tests/desktop/?width={width}&height={height}&{query}"></iframe>
        <script>
          const frame = document.querySelector("iframe");
          const poll = setInterval(() => {{
            const page = frame.contentDocument;
            if (!["PASS", "FAIL"].includes(page.title)) return;
            clearInterval(poll);
            document.title = page.title;
            if (page.title === "FAIL") document.body.textContent = page.body.textContent;
          }}, 50);
        </script>
    """)


def valid_screenshot(data):
    if not data.startswith(b"\x89PNG\r\n\x1a\n") or data[12:24] != b"IHDR" + struct.pack(">II", 460, 560):
        return False
    offset = 8
    has_image = False
    while offset + 12 <= len(data):
        length = int.from_bytes(data[offset:offset + 4], "big")
        end = offset + 8 + length
        if end + 4 > len(data) or zlib.crc32(data[offset + 4:end]) != int.from_bytes(data[end:end + 4], "big"):
            return False
        kind = data[offset + 4:offset + 8]
        offset = end + 4
        if kind == b"IEND":
            return has_image and length == 0 and offset == len(data)
        if kind == b"IDAT" and length:
            has_image = True
    return False


def capture(port, work):
    updates = []
    for page in ("signin", "status"):
        output = Path(work) / f"{page}.png"
        target = Path("docs") / output.name
        frame(Path(work) / "public", page, 460, 560, f"preview={page}")
        check(port, 460, 560, Path(work) / page, "--hide-scrollbars", f"--screenshot={output}",
              screenshot=True)
        data = output.read_bytes()
        if not valid_screenshot(data):
            raise SystemExit(f"Invalid {page} screenshot")
        if not target.exists() or target.read_bytes() != data:
            updates.append((output, target))
    for output, target in updates:
        shutil.copyfile(output, target)


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--screenshots", action="store_true")
    args = parser.parse_args()
    with tempfile.TemporaryDirectory() as work:
        root = Path(work) / "public"
        assets = Path("cmd/grove-desktop/assets")
        (root / assets).mkdir(parents=True)
        for name in ("app.js", "index.html", "style.css"):
            shutil.copyfile(assets / name, root / assets / name)
        for name in ("grove.svg", "pines.svg", "pines-dark.svg"):
            shutil.copyfile(assets / name, root / name)
        fixture = Path("tests/desktop")
        (root / fixture).mkdir(parents=True)
        for name in ("fixture.js", "index.html"):
            shutil.copyfile(fixture / name, root / fixture / name)

        handler = partial(SimpleHTTPRequestHandler, directory=root)
        with ThreadingHTTPServer(("127.0.0.1", 0), handler) as server:
            thread = threading.Thread(target=server.serve_forever)
            thread.start()
            try:
                cases = (
                    (420, 900, "420x900"),
                    (760, 900, "760x900"),
                    (829, 812, "829x812"),
                    (1000, 900, "1000x900"),
                    (420, 440, "420x440"),
                    (460, 560, "460x560"),
                    (760, 900, "760x900-dark", "--force-dark-mode", "--force-prefers-reduced-motion"),
                )
                for width, height, name, *flags in cases:
                    frame(root, name, width, height, f"case={name}")
                    check(server.server_port, width, height, Path(work) / name, *flags)
                if args.screenshots:
                    capture(server.server_port, work)
            finally:
                server.shutdown()
                thread.join()


if __name__ == "__main__":
    main()
