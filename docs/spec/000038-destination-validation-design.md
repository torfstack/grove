# Large-tree destination validation

[GROV-25](https://torfstack.atlassian.net/browse/GROV-25) investigates the
[GROV-24](000037-sync-reliability-design.md) timeouts. Avoid repeating a
full set of name probes for a content edit when a fresh local scan already
demonstrates exact coexistence. Preserve full validation for a new name,
a type mismatch or a missing baseline path. Keep publication checks and
the exclusive profile and destination leases. Recovery may remove only
verified empty artifacts owned by the probe.

Measure idle and one-file sync separately from population. Count journal
writes in full validation. Exercise the disk and race variants under their
original limits without adding the sustained test to routine runs.
