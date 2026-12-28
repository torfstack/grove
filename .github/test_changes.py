import json
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest


SCRIPT = Path(__file__).with_name("changes.py").resolve()


class GitFixture(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.root = Path(temp.name)
        self.git("init", "-q")
        self.git("config", "core.hooksPath", "/dev/null")
        self.git("config", "commit.gpgSign", "false")
        self.git("config", "user.name", "CI fixture")
        self.git("config", "user.email", "ci@example.invalid")
        self.base = self.commit("main.go")

    def git(self, *args):
        return subprocess.check_output(["git", *args], cwd=self.root).decode().strip()

    def commit(self, *paths):
        for name in paths:
            path = self.root / name
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_text("fixture")
        self.git("add", "-A")
        self.git("commit", "-qm", "fixture")
        return self.git("rev-parse", "HEAD")


class ChangesTest(GitFixture):
    def check(self, base, head, expected, workflows=False):
        for event, payload in [
            ("push", {"before": base, "after": head}),
            ("pull_request", {"pull_request": {
                "base": {"sha": base}, "head": {"sha": head},
            }}),
        ]:
            with self.subTest(event=event, base=base, head=head):
                result = subprocess.check_output(
                    [sys.executable, SCRIPT, event], input=json.dumps(payload),
                    cwd=self.root, text=True,
                )
                self.assertEqual(result.splitlines(), [
                    f"markdown={str(expected).lower()}",
                    f"workflows={str(workflows).lower()}",
                ])

    def test_entire_range(self):
        docs = self.commit("README.md", "docs/line\nbreak.md", "contrib/linux/README.md")
        self.check(self.base, docs, True)
        code = self.commit("new.go")
        self.check(docs, code, False)
        self.check(self.base, code, False)
        more_docs = self.commit("more.md")
        self.check(self.base, more_docs, False)
        self.check(code, more_docs, True)

    def test_old_path_matters(self):
        self.git("mv", "main.go", "notes.md")
        renamed = self.commit()
        self.check(self.base, renamed, False)
        self.git("rm", "-q", "notes.md")
        self.check(renamed, self.commit(), True)

    def test_code_deletion(self):
        self.git("rm", "-q", "main.go")
        self.check(self.base, self.commit("guide.md"), False)

    def test_large_mixed_change(self):
        head = self.commit(*(f"docs/{i}.md" for i in range(350)), "z.go")
        self.check(self.base, head, False)

    def test_missing_or_empty_range(self):
        self.check("0" * 40, self.base, False, workflows=True)
        self.check(self.base, self.base, False, workflows=True)

    def test_workflow_inputs(self):
        base = self.base
        for path in (".github/workflows/ci.yml", ".github/changes.py", "mise.toml"):
            head = self.commit(path)
            self.check(base, head, False, workflows=True)
            base = head

    def test_base_advanced(self):
        docs = self.commit("one.md")
        self.git("checkout", "-q", "--detach", self.base)
        new_base = self.commit("other.go")
        payload = {"pull_request": {"base": {"sha": new_base}, "head": {"sha": docs}}}
        result = subprocess.check_output(
            [sys.executable, SCRIPT, "pull_request"], input=json.dumps(payload),
            cwd=self.root, text=True,
        )
        self.assertEqual(result.splitlines(), ["markdown=true", "workflows=false"])


if __name__ == "__main__":
    unittest.main()
