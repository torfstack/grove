# Desktop sync diagnostics

Implement [spec 34](../spec/000034-sync-diagnostics-design.md).

1. Preserve typed access failures through ordinary and resumable Drive requests. Test redaction and single-attempt uploads.
2. Classify desktop attempts before optional notifications. Validate persisted reasons and clear them on success.
3. Render guidance alongside existing timestamps and profile details. Verify recovery, interruption, conflicts, account checks and successful retry in the browser fixture.
