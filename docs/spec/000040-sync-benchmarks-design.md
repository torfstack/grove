# Offline sync benchmarks

[GROV-30](https://torfstack.atlassian.net/browse/GROV-30) makes the
[large-tree performance work](000038-destination-validation-design.md)
repeatable. Measure fresh download, idle sync and one remote content edit
on 1,000 small files. Compare a flat directory with a two-level hierarchy
at the same file count.

Use synthetic Drive metadata and bytes, temporary profiles and real local
filesystem operations. Exclude fixture preparation and verification from
timings. Check transfer counts and file contents on each iteration. Report
elapsed time, allocated bytes and allocations per operation. Keep benchmarks
opt-in and document the host and storage used for the baseline. Avoid fixed
timing thresholds across machines.
