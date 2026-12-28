import hashlib
import json
from http.server import BaseHTTPRequestHandler, HTTPServer
from pathlib import Path
from urllib.parse import parse_qs, urlsplit

home = Path.home()
config = home / ".config/grove/desktop"
config.mkdir(parents=True, mode=0o700)
client = home / "client.json"
client.write_text(json.dumps(dict(installed=dict(client_id="fixture", client_secret="fixture"))))
token = config / "token.json"
token.touch(mode=0o600)
token.write_text(json.dumps(dict(version=1, client_id="fixture", client_secret_path=str(client),
    scopes=["https://www.googleapis.com/auth/drive"], token=dict(access_token="fixture", refresh_token="fixture"))))
remote = home / "remote"
remote.write_bytes(b"first")
folder = "application/vnd.google-apps.folder"

def metadata():
    data = remote.read_bytes()
    version = {b"first": "1", b"second": "2"}[data]
    return dict(id="doc", name="doc", mimeType="text/plain", parents=["chosen"], ownedByMe=True,
                size=str(len(data)), md5Checksum=hashlib.md5(data).hexdigest(), version=version,
                headRevisionId="rev"+version, modifiedTime="2026-01-02T00:00:00Z", capabilities=dict(canDownload=True))

class Drive(BaseHTTPRequestHandler):
    def log_message(self, *args):
        pass

    def send(self, value):
        self.send_response(200)
        self.end_headers()
        self.wfile.write(value if isinstance(value, bytes) else json.dumps(value).encode())

    def do_GET(self):
        url = urlsplit(self.path)
        query = parse_qs(url.query)
        key = url.path.split("/")[-1]
        objects = {name:dict(id=name, name=name, mimeType=folder, ownedByMe=True, version="1",
                             parents=[] if name=="drive" else ["drive"]) for name in ("drive","chosen","excluded")}
        objects["doc"] = metadata()
        if (home/"uploaded").exists():
            objects["new"] = json.loads((home/"uploaded").read_text())
        if key == "files":
            return self.send(dict(files=[o for o in objects.values() if o["parents"] and
                "'"+o["parents"][0]+"' in parents" in query["q"][0] and
                ("mimeType =" not in query["q"][0] or o["mimeType"]==folder)]))
        if key == "generateIds":
            return self.send(dict(ids=["new"]))
        if key == "root":
            key = "drive"
        if key not in objects:
            return self.send_error(404)
        media = home / "received" if key == "new" else remote
        self.send(media.read_bytes() if "alt" in query else objects[key])

    def do_POST(self):
        self.server.pending = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        self.send_response(200)
        self.send_header("Location","http://127.0.0.1:8899/chunk")
        self.end_headers()

    def do_PUT(self):
        data = self.rfile.read(int(self.headers["Content-Length"]))
        f = dict(metadata(), **self.server.pending)
        f.update(size=str(len(data)), md5Checksum=hashlib.md5(data).hexdigest())
        (home/"uploaded").write_text(json.dumps(f))
        (home/"received").write_bytes(data)
        self.send(f)

server = HTTPServer(("127.0.0.1",8899),Drive)
Path("/run/grove-fixture/ready").touch()
server.serve_forever()
