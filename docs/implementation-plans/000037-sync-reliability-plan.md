# Linux reliability acceptance

Follow [spec 37](../spec/000037-sync-reliability-design.md).

1. Extend the existing upload fixture with a mutable file set, repeated
   outages, incomplete listings and partial reads. Verify convergence,
   mutation counts, no-op behavior and conflict retention.
2. Run the daemon process ownership and signal checks. Reuse its synthetic
   HTTP fixture and saved profile across two isolated Linux logins.
3. Record run measurements, test boundaries and cleanup in TESTBED.
