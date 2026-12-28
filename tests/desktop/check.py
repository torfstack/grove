"""Run the synthetic Wails fixture in a fresh Chromium profile per width."""

import shutil
import subprocess
import tempfile
import threading
from functools import partial
from http.server import SimpleHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path


def check(port, width, profile):
    result = subprocess.run(
        [
            "chromium", "--headless", "--no-first-run", "--disable-background-networking",
            f"--user-data-dir={profile}", "--window-size=1024,1100",
            "--virtual-time-budget=10000", "--dump-dom",
            f"http://127.0.0.1:{port}/{width}.html",
        ],
        capture_output=True, text=True, timeout=45,
    )
    if result.returncode or "<title>PASS</title>" not in result.stdout:
        raise SystemExit(f"Desktop fixture failed at {width}px\n{result.stderr[-1500:]}\n{result.stdout[-1500:]}")
    print(f"PASS at {width}px")


def main():
    with tempfile.TemporaryDirectory() as work:
        root = Path(work) / "public"
        assets = Path("cmd/grove-desktop/assets")
        (root / assets).mkdir(parents=True)
        for name in ("app.js", "index.html", "style.css"):
            shutil.copyfile(assets / name, root / assets / name)
        shutil.copyfile(assets / "grove.svg", root / "grove.svg")
        fixture = Path("tests/desktop")
        (root / fixture).mkdir(parents=True)
        for name in ("fixture.js", "index.html"):
            shutil.copyfile(fixture / name, root / fixture / name)

        handler = partial(SimpleHTTPRequestHandler, directory=root)
        with ThreadingHTTPServer(("127.0.0.1", 0), handler) as server:
            thread = threading.Thread(target=server.serve_forever)
            thread.start()
            try:
                for width in (420, 760):
                    # Chromium clamps top-level windows to a minimum width.
                    (root / f"{width}.html").write_text(f"""
                        <link rel="icon" href="data:,">
                        <iframe width="{width}" height="900" src="/tests/desktop/?width={width}"></iframe>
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
                    check(server.server_port, width, Path(work) / str(width))
            finally:
                server.shutdown()
                thread.join()


if __name__ == "__main__":
    main()
