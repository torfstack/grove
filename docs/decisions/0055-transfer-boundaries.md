# Separate transfer capabilities inside the shared engine

[GROV-119](https://torfstack.atlassian.net/browse/GROV-119) keeps one profile writer and the existing destination lease. The executor coordinates operation order, journal transitions, moves, replacements, trash, verification and batched completion. Its [constructors](../../internal/syncengine/boundaries.go) supply these package-private components for individual operations.

- The upload source reads and stages a local file. Conflict capture reuses it. The conflict handler verifies and installs candidates, and delegates an explicit upload through a callback.
- The upload writer has the capability to allocate IDs, create objects and replace content. The replay component can read media and manage revisions, including retaining competing revisions. It has no content writer. Both paths use the same journal operations.
- The download publisher handles named and anonymous staging, verification, publication and pending recovery. A per-run download session carries read-ahead and deferred completion across operations. Queue shutdown cancels reads before joining workers. The run holds the destination and profile locks until shutdown completes.

The components read shallow snapshots. Any changes to shared slice contents or pointed-to records still require independent storage under the [commit contract](0054-state-commit.md). The design avoids another mutable owner of the profile, preserves the single ordered transfer loop and keeps the package graph unchanged. A package split would require exporting journal internals or adding a second boundary around them.

## Verification

The [audit commands](../SYNC-ARCHITECTURE-AUDIT.md#reproduction) measured 44 executor methods across 10 Linux files, down from 88 across 17. Direct state references through e or ex span 10 files, down from 15. Access via snapshots is counted separately by inspection. The default and tagged graphs retain 18 packages with 40 edges and 19 packages with 46 edges. Neither has a forbidden engine path.

Test replay with a reader and revision store that cannot issue content writes. Reopen interrupted states at the same boundaries as before extraction. Verify shutdown joins workers, canceled transfers release reservations and a concurrent writer stays excluded. Keep stage identity, competing revision capture and incomplete listing checks in the offline race suite.
