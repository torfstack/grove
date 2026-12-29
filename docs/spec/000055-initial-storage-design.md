# Initial queue and storage timing

[Issue 93](https://github.com/torfstack/grove/issues/93) follows the [grouped metadata experiment](../TESTBED.md#grouping-metadata-checks). Determine how much wall time the ordered writer spends waiting for media or verification. Compare bounded read-ahead on the same live fixture. Preserve the existing payload limit, freshness rules, single writer, durability barriers and recovery behavior.

Make the 101-file, 1 KiB workload repeatable offline on a selected filesystem. Use fresh state for each sample, verify every file outside the timer and report elapsed time separately from cumulative allocations. Avoid host-specific CI thresholds.
