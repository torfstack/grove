from pathlib import Path
import subprocess
import tempfile
import unittest
from unittest.mock import patch

import quality


class MetricsTest(unittest.TestCase):
    def test_metrics_use_only_checkout_and_publish_failures(self):
        for flags, tags, code in [([], "", 0), (["--desktop"], "grove_desktop", 1)]:
            command = ["go", "run", "./.github/metrics", tags]
            result = subprocess.CompletedProcess(command, code, stdout="report")
            with (self.subTest(tags=tags), patch("sys.argv", ["quality.py", "--metrics", *flags]),
                  patch("quality.archive") as archive, patch("quality.publish") as publish,
                  patch("subprocess.run", return_value=result) as run):
                if code:
                    with self.assertRaises(subprocess.CalledProcessError):
                        quality.main()
                else:
                    quality.main()
                archive.assert_not_called()
                run.assert_called_once_with(command, stdout=subprocess.PIPE, text=True)
                publish.assert_called_once_with("report")


class CoverageTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.profile = Path(tmp.name) / "coverage.out"

    def test_weighted_summary_and_delta(self):
        self.profile.write_text("mode: set\ngithub.com/torfstack/grove/a/a.go:1.2,3.4 3 1\n"
                                "github.com/torfstack/grove/b/b.go:1.2,3.4 1 0\n")
        totals = quality.coverage(self.profile)
        report = quality.summary(totals, {"Total": (1, 2)}, "offline")
        self.assertIn("Total | 75.0% | +25.0 pp", report)
        self.assertIn("b | 0.0% | n/a", report)
        self.assertNotIn(str(self.profile.parent), report)
        self.assertIn("n/a", quality.summary(totals, {}, "offline"))

    def test_invalid_profiles_fail(self):
        with self.assertRaises(FileNotFoundError):
            quality.coverage(self.profile)
        for data in ("", "mode: set\n", "broken", "mode: set\nbad 1 1\n",
                     "mode: set\ngithub.com/torfstack/grove/a/a.go:1.2,3.4 3 -1\n"):
            self.profile.write_text(data)
            with self.subTest(data=data), self.assertRaises(ValueError):
                quality.coverage(self.profile)

    def test_failed_tests_cannot_reuse_old_report(self):
        self.profile.write_text("old")
        with patch("subprocess.run", side_effect=subprocess.CalledProcessError(1, "go")):
            with self.assertRaises(subprocess.CalledProcessError):
                quality.measure(Path("."), self.profile, False)
        self.assertFalse(self.profile.exists())


if __name__ == "__main__":
    unittest.main()
