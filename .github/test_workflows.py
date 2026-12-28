"""Run Grove's workflow conditions with disposable Git history and marker jobs."""

import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import unittest

import yaml

from test_changes import GitFixture


SOURCE = Path(__file__).resolve().parent
PACKAGES = ["package"] * 4
SCANS = ["analyze"] * 2
PR_JOBS = {
    "ci": ["check"],
    "codeql": SCANS,
    "dependency-review": ["review"],
    "linux-release": PACKAGES,
}


class WorkflowTest(GitFixture):
    def setUp(self):
        super().setUp()
        self.git("branch", "-M", "main")
        self.git("remote", "add", "origin", "https://github.com/example/fixture.git")
        actions = self.root / ".github"
        workflows = actions / "workflows"
        workflows.mkdir(parents=True)
        shutil.copy(SOURCE / "changes.py", actions)
        shutil.copy(SOURCE / "workflows/changes.yml", workflows)
        for name in PR_JOBS:
            path = SOURCE / "workflows" / f"{name}.yml"
            workflow = yaml.safe_load(path.read_text())
            # PyYAML reads the unquoted key "on" as a YAML 1.1 boolean.
            if True in workflow:
                workflow["on"] = workflow.pop(True)
            for job_id, job in workflow["jobs"].items():
                if job_id == "changes":
                    self.assertEqual(job["uses"], "./.github/workflows/changes.yml")
                    continue
                self.assertIn("steps", job)
                job["steps"] = [{"run": 'echo "$GITHUB_JOB" >> "$MARKERS"'}]
            (workflows / path.name).write_text(yaml.safe_dump(workflow))
        self.base = self.commit("README.md")

    def check(self, workflow, event, payload, expected, markdown=None):
        with self.subTest(workflow=workflow, event=event, expected=expected):
            temp = tempfile.TemporaryDirectory()
            self.addCleanup(temp.cleanup)
            home = Path(temp.name)
            event_file = home / "event.json"
            event_file.write_text(json.dumps(payload))
            markers = home / "jobs"
            markers.write_text("")
            run = subprocess.run(
                ["act", event, "-W", f".github/workflows/{workflow}.yml",
                 "-P", "ubuntu-latest=-self-hosted", "--no-cache-server",
                 "--action-offline-mode", "--container-daemon-socket", "-",
                 "--env", f"MARKERS={markers}", "-e", event_file],
                cwd=self.root, env={"PATH": os.environ["PATH"], "HOME": str(home)},
                stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, timeout=30,
            )
            self.assertEqual(run.returncode, 0, run.stdout)
            self.assertCountEqual(markers.read_text().splitlines(), expected, run.stdout)
            if markdown is None:
                self.assertNotIn("::set-output:: markdown=", run.stdout)
            else:
                self.assertIn(f"::set-output:: markdown={str(markdown).lower()}", run.stdout)

    def pr(self, head, docs, action="opened"):
        payload = {"action": action, "number": 1, "pull_request": {
            "base": {"sha": self.base, "ref": "main"},
            "head": {"sha": head, "ref": "feature"},
        }}
        for workflow, jobs in PR_JOBS.items():
            self.check(workflow, "pull_request", payload, [] if docs else jobs, docs)

    def test_docs_then_code(self):
        self.pr(self.commit("contrib/linux/guide.md"), True)
        self.pr(self.commit("contrib/linux/build.sh"), False, "synchronize")
        self.pr(self.commit("docs/more.md"), False, "synchronize")

    def test_code_only(self):
        self.pr(self.commit("contrib/linux/build.sh"), False)

    def test_main_push(self):
        docs = self.commit("docs/setup.md")
        for before, markdown in [(self.base, True), ("0" * 40, False)]:
            payload = {"before": before, "after": docs, "ref": "refs/heads/main"}
            self.check("ci", "push", payload, [] if markdown else ["check"], markdown)
            self.check("codeql", "push", payload, [] if markdown else SCANS, markdown)

    def test_schedule(self):
        self.check("codeql", "schedule", {"schedule": "23 7 * * 1"}, SCANS)

    def test_release(self):
        self.check("linux-release", "workflow_dispatch", {}, PACKAGES)
        self.check("linux-release", "push", {"ref": "refs/tags/v0.0.1"}, PACKAGES + ["draft"])


if __name__ == "__main__":
    unittest.main(verbosity=2)
