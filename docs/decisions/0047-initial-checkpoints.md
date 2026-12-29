# Checkpoint initial sync history

[Spec 53](../spec/000053-initial-state-design.md) extends [probe ownership](0037-destination-validation.md) and [initial downloads](0046-verified-reads.md). Rewriting the entire probe plan and growing baseline on each transition dominated the [local benchmark](../TESTBED.md#initial-read-scaling). Deferring writes would leave a crash window. Keep every durability barrier and reduce what each save writes.

## Commit boundary

During append-only initial population the profile writer creates one private, exclusive file named `.grove-initial-<nonce>` when the probe plan or completed baseline reaches 32 entries. The header records the profile binding, nonce, logical state version and any probe plan. Subsequent JSON records store identity updates, including fallback after failed links, or blocks of 32 completed entries. Sync the directory after creation and the file after appending before publishing a reference.

The version 4 envelope in `state.json` is the commit point. It retains pending state and up to 31 recent completed entries alongside the committed byte length, count, SHA-256 and history identifier. Every update uses the existing atomic replacement and directory sync. An append or publication failure stops the writer. With the profile lock held, a subsequent run reads the last published prefix and writes a new generation if needed. No process appends to another run's history.

## Recovery

Readers accept only the referenced regular file, check the header and committed prefix, restore the logical version and run ordinary state validation. Bytes beyond the published length have no authority. The digest detects accidental corruption. A malicious writer with access to the profile could replace both files. Apply probe identity updates in order only while that probe is active. The file manager can temporarily return no badges if an old generation disappears during a read.

On successful population, publish a self-contained state file before removing the obsolete history by file identity. A crash or I/O error can leave an unreferenced private file. Avoid wildcard cleanup. Keep the entire private profile directory together during interruption recovery.

Mixed plans, two-way operations and completed profiles still use the ordinary state format. No earlier release migration is needed under the pre-release policy.
