"""Check missing service and stale menu actions in the disposable account."""
import json
import subprocess
from pathlib import Path

helper = "/usr/lib/grove/grove-files"
path = "/home/tester/Files/synced.txt"
query = {"paths": [path]}
badge = json.loads(subprocess.check_output([helper], input=json.dumps(query).encode()))[path]
assert badge["account"] == 2 and badge["canSync"]
query.update(action="sync", account=2, key=badge["key"])
assert subprocess.run([helper], input=json.dumps(query).encode()).returncode == 1
assert not Path("/home/tester/.config/grove/daemons/desktop2.json").exists()
print("Missing service PASS")

pin = Path("/home/tester/.config/grove/accounts.json")
saved = pin.read_bytes()
pin.unlink()
try:
    lookup = json.dumps({"paths": [path]}).encode()
    assert json.loads(subprocess.check_output([helper], input=lookup)) == {}
    query["action"] = "status"
    assert subprocess.run([helper], input=json.dumps(query).encode()).returncode == 1
    assert not pin.exists()
finally:
    pin.write_bytes(saved)
    pin.chmod(0o600)
print("Missing registry and stale status action PASS")
