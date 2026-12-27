# Recent activity implementation

[Design](../spec/000025-desktop-activity-design.md)

1. Opt desktop provisioning and daemon runs into activity recording. Observe operations inside the existing profile lock and commit advisory snapshots separately from sync state.
2. Expose read-only history for the recorded desktop profile. Render timestamps, relative paths, reasons and filters. Refresh while the view is open.
3. Exercise transfers, skips, failures, retries, interruption, retention, privacy and isolation with fake providers. Check filtering and refresh with a mocked window, then run Linux verification.
