# Initial state persistence

Implement [spec 53](../spec/000053-initial-state-design.md).

1. Test interrupted appends, invalid history, reader agreement and resumption.
2. Journal a bounded tail beside a durable reference to the completed prefix. Hydrate and validate through one reader.
3. Enable the writer only for append-only initial plans. Compact on success and clean up obsolete history after durable replacement.
4. Repeat the 1,000 and 10,000 file tests, profile CPU, and verify offline and race checks.
