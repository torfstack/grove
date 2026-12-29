# Durable initial sync checkpoints

[Issue 87](https://github.com/torfstack/grove/issues/87) follows the [large-tree measurements](../TESTBED.md#initial-read-scaling). During append-only initial downloads, write the probe plan once, persist ownership changes before linking, and bound the completed history serialized at each pending phase. Preserve every intent, temporary identity, verified hash, publication barrier and profile lock.

A published state must identify exactly the committed entries, even if a process dies during the next write. Reject missing, truncated, substituted and corrupt history before opening Drive. All profile consumers must read the same logical state. Return to one self-contained state file on successful population. Leave mixed plans, two-way operations and completed profiles on the existing write path.
