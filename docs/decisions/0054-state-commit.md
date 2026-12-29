# Commit related sync state together

[GROV-115](https://torfstack.atlassian.net/browse/GROV-115) follows the [architecture audit](../SYNC-ARCHITECTURE-AUDIT.md). The executor proposes a state and passes it to persist. The run owns the writer, profile lock and destination lease. The callback serializes the proposed state. If it reports failure, restore the previous in-memory state, stop the operation and reload the profile on restart.

A value copy shares storage for slices, maps and pointers. Allocate independent storage before overwriting retained entries. Conflict removal builds a new list. Normalization copies the list and any candidate set that needs sorting. Record the normalized candidate at capture so a replay journal agrees with the persisted conflict. Named downloads copy the pending record before advancing its phase.

A rejected write and an error after rename look alike to the caller. Memory rollback cannot undo a visible rename. Keep evidence through failure and never perform a compensating save. For cloud installation the baseline and conflict removal must become visible in the same replacement. An interrupted cleanup can leave private stages. Verify identity before any later removal.

The only executor calls to the raw writer are persist and the [deferred completion flush](0050-combined-journal.md). A flush has already advanced memory and clears the outstanding flag before writing, so error handling cannot repeat an ambiguous replacement. Service initialization, probes and the checkpoint writer retain their separate lifetimes.

## Verification

The rejected and write-then-error cases reopen disk state independently of the current in-memory snapshot. Tests cover first and middle conflict removal, stage retention and successful cleanup, download intent and verification, interrupted upload replay and deferred completion.

On Linux tmpfs the [101-file benchmark](../TESTBED.md#combined-initial-journal-saves) made 113 replacements of state.json and 446 fsync calls both before and after the change. Trace one iteration with strace following threads and counting rename, renameat, renameat2 and fsync. Count a split syscall once and check its resumed result. The counts measure this fixture, not a timing guarantee.
