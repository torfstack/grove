# Overlap initial media reads in memory

[Spec 42](../spec/000042-initial-media-design.md) retains one pending
file on disk. A window of four files up to 1 MiB each bounds buffered
content to 4 MiB per active profile. Each worker uses the same Drive
client and bandwidth limiter. Only the executor touches local files,
verifies hashes, fetches fresh metadata and changes the journal.
A failure can waste up to three later reads. Restart fetches those
bytes again. Incremental plans and large files keep streaming.

[Decision 46](0046-verified-reads.md) updates the window and verification scheduling while retaining the same payload budget.
