# Test GitHub Actions job selection with act

[GROV-29](https://torfstack.atlassian.net/browse/GROV-29) extends the
[changed-path tests](0038-markdown-ci.md) to cover the conditions that
consume the reusable workflow's output. Run `mise run test-ci` from a
trusted checkout on Linux with Git, Bash, Python 3 and PyYAML. Install
`python3-yaml` on Debian or Ubuntu, or `python-yaml` on Arch.
`mise install act` installs the pinned runner.

The Python suite creates local Git commits, synthetic event files and a
temporary home. It runs the shared change detector with act's host runner.
For each caller it preserves dependencies, matrices and job conditions,
replacing downstream steps with writes to a temporary file. The tests
compare the recorded job IDs and counts against the expected jobs.

| Event | Expected behavior |
| --- | --- |
| Markdown-only PR | Detect Markdown and skip downstream jobs |
| Code-only PR or code added to a docs PR | Run Linux checks, both scans, dependency review and four package jobs for the Linux packaging paths in the fixture |
| Later docs commit on the same mixed PR | Keep all those jobs enabled |
| Markdown-only main push | Skip Linux checks and both scans |
| Missing previous commit on a main push | Run Linux checks and both scans |
| Weekly schedule | Run both CodeQL jobs |
| Manual packaging or version tag | Run four package jobs and select draft creation only on the tag |

This exercises job selection after dispatch. GitHub still controls event
filters, branch protection, permissions and cancellation. The suite does
not execute real build, analysis or publishing steps. The host runner
executes repository code directly, so the temporary home is no security
boundary. No GitHub token, Drive grant or Docker daemon is required.

Linux CI keeps the fast Git tests for code changes. It also runs the
integration suite when the diff includes `.github/` or `mise.toml`, or
when the comparison is uncertain. Markdown-only changes still skip the
Linux job.
