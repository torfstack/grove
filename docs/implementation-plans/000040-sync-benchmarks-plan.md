# Offline sync benchmark plan

Implement the [benchmark design](../spec/000040-sync-benchmarks-design.md).

1. Build deterministic listings with indexed metadata and content. Use
   the download test harness with a private registry per profile.
2. Run each initial sync in a fresh destination. Prepopulate the idle
   and update profiles once before timing. Change one same-size file
   before each update and check the resulting tree outside the timer.
3. Expose `mise run bench`, check repeated iterations and record five
   samples per case in the [testbed](../TESTBED.md#offline-sync-benchmarks).
4. Verify the normal offline, race and lint checks independently.
