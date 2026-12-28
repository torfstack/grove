# Skip code checks for Markdown-only changes

[GROV-28](https://torfstack.atlassian.net/browse/GROV-28) keeps the
existing workflow triggers. A shared read-only job checks the changed
paths before Linux checks, CodeQL, dependency review and the Linux
release dry run. This includes Markdown under `contrib/linux`. Job-level
conditions let GitHub report a skipped job even when a check is required.

Compare each PR head to its merge base with the target branch. Compare
the before and after commits for a push to main. Use local Git history
to avoid truncated changed-file lists. Treat a rename as deletion plus
addition. Skip only for a nonempty diff where every path ends in `.md`.
An ambiguous merge base, missing commit or unavailable result leaves
code checks enabled. A failed detector job remains visible in CI.

Only superseded runs of the same PR cancel each other. A documentation
push must not cancel an earlier code push or a scheduled scan. Weekly
CodeQL scans, manual packaging and tagged releases bypass detection.

Run `python3 .github/test_changes.py` for local PR and push fixtures.
On GitHub, check a Markdown-only PR and then add code to the same PR.
The second run must use the full PR diff even if a later commit edits
only documentation.
