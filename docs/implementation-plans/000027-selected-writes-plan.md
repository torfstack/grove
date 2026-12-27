# Selected-folder uploads

Implement [spec 27](../spec/000027-selected-writes-design.md).

1. Scope scans, planning and recovery to the current selection while preserving the full stored baseline.
2. Check parent identity before uploads and require explicit review before Trash.
3. Exercise conflicts, interruptions, re-selection, incomplete scans and writer contention with fake Drive providers.
4. Enable setup and settings, reconcile pending selections in the daemon and verify Linux builds and tests.
