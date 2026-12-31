"""Run the synthetic Wails fixture in a fresh Chromium profile per viewport."""

import argparse
import os
import shutil
import subprocess
import tempfile
import threading
from functools import partial
from http.server import SimpleHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path


def check(port, width, height, profile, *flags):
    result = subprocess.run(
        [
            "chromium", "--headless", "--no-first-run", "--disable-background-networking",
            f"--user-data-dir={profile}", "--window-size=1024,1100",
            "--virtual-time-budget=10000", "--dump-dom", *flags,
            f"http://127.0.0.1:{port}/{profile.name}.html",
        ],
        capture_output=True, text=True, timeout=45,
    )
    if result.returncode or "<title>PASS</title>" not in result.stdout:
        raise SystemExit(f"Desktop fixture failed at {width} × {height}\n{result.stderr[-1500:]}\n{result.stdout[-1500:]}")
    print(f"PASS at {width} × {height}", *flags)


def capture(port, work):
    for page in ("signin", "status"):
        output = Path(work) / f"{page}.png"
        (Path(work) / "public" / f"{page}.html").write_text(f"""
            <style>body {{ margin: 0 }} iframe {{ display: block; border: 0 }}</style>
            <iframe width="460" height="560" src="/tests/desktop/?preview={page}&width=460&height=560"></iframe>
        """)
        subprocess.run([
            "chromium", "--headless", "--no-first-run", "--disable-background-networking",
            f"--user-data-dir={work}/{page}", "--window-size=460,560",
            "--hide-scrollbars", "--virtual-time-budget=3000", f"--screenshot={output}",
            f"http://127.0.0.1:{port}/{page}.html",
        ], check=True, timeout=45, env=dict(os.environ, TZ="UTC", LANG="en_US.UTF-8"))
        shutil.copyfile(output, f"docs/{page}.png")


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--screenshots", action="store_true")
    args = parser.parse_args()
    with tempfile.TemporaryDirectory() as work:
        root = Path(work) / "public"
        assets = Path("cmd/grove-desktop/assets")
        (root / assets).mkdir(parents=True)
        for name in ("app.js", "companion.js", "preferences.js", "index.html", "style.css"):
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
                    (420, 440, "420x440"),
                    (460, 560, "460x560"),
                    (760, 900, "760x900-dark", "--force-dark-mode", "--force-prefers-reduced-motion"),
                )
                for width, height, name, *flags in cases:
                    # Chromium clamps top-level windows to a minimum width.
                    (root / f"{name}.html").write_text(f"""
                        <link rel="icon" href="data:,">
                        <iframe width="{width}" height="{height}" src="/tests/desktop/?width={width}&height={height}&case={name}"></iframe>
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
                    check(server.server_port, width, height, Path(work) / name, *flags)
                if args.screenshots:
                    capture(server.server_port, work)
            finally:
                server.shutdown()
                thread.join()


if __name__ == "__main__":
    main()
