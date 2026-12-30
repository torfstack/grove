# Two-pine status icons

[GROV-145](https://torfstack.atlassian.net/browse/GROV-145) adopts the supplied
two-pine artwork. The larger tree remains visible when a state symbol replaces
the smaller tree. Idle means no more specific indication. It makes no claim
about remote freshness.

## Direction

A two-way profile may download, upload or do neither. Pending counts include
queued work. Use a single arrow only when the daemon owns the profile, its
latest phase is syncing and exactly one media direction is observed.

For [offline inspection](../ARCHITECTURE.md#linux-tray-boundary), the daemon
holds a best-effort advisory lease on `download.lock` or `upload.lock` in the
profile during media I/O. Downloads include exports and revisions. Concurrent
readers share one signal until the last finishes. A crash releases the leases.
The files can remain empty on disk. Their existence conveys no state.

These signals convey no filename, count or identity. They grant no authority
over the profile. They never replace daemon or writer locks. An unavailable
probe, overlapping directions or no observed transfer gives paired arrows.
Short transfers may finish between polls. Existing attention conditions take
precedence. No transfer direction is persisted in the status record.

## Motion

Use static tray icons to avoid repeated D-Bus image updates and keep macOS
template masks distinct. Animate only the two arrows in the visible desktop
status header during an active sync, respecting reduced motion. The existing
landscape illustration remains separate.
