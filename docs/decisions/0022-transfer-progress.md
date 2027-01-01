# Transfer progress

Use advisory counts in the private daemon status record. Intermediate
writes are best effort and never change recovery intent. Normal attempt
boundary writes remain mandatory. Keep affected paths out of that record
and CLI status JSON. The local desktop reads them from validated profile
state under the existing lock, so they can be unavailable during a sync.

## Desktop byte progress

Use separate cumulative download and upload counts for each file plan.
Measure file bodies read by the client, including overlapping downloads.
Historical revision reads and native document exports have no corresponding
planned file size and stay outside these counters. Replanning resets both
directions. Use an unknown total for uncertain sizes and conflict captures.

Only a finished operation decreases the remaining file count. Reading the
last upload byte can precede Drive confirmation. Keep the percentage below
100 until all operations in that direction finish. Clear the counters at
the attempt boundary and expose byte progress only during an owned sync.
The tray continues to use the live leases in [decision 58](0058-transfer-icons.md).
