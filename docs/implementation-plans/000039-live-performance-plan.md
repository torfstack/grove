# Live Drive performance plan

Implement the [live performance design](../spec/000039-live-performance-design.md)
in the existing live test package.

1. Check both opt-ins and the dedicated token and run paths. Register
   cleanup before seeding 101 distinct 1 KiB files.
2. Count GET attempts around the authenticated Drive transport. Time
   each sync separately from fixture operations and local verification.
3. Check pagination and download counts, replace one file through the
   fixture API and verify the target tree after that sync and each idle run.
4. Exercise each gate independently, run the offline and race suites,
   then record the live results and cleanup in the
   [testbed](../TESTBED.md#live-drive-performance).
