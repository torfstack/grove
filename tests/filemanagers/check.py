"""Check that the isolated account cannot start sync without a verified service."""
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
