# Skipped files in desktop download-only sync

[Issue #195](https://github.com/torfstack/grove/issues/195) allows an owned
file that Grove cannot download or verify to coexist with a successful
download of the other files. This applies to desktop download-only setup,
the corresponding daemon attempts and folder or exclusion reviews. Standalone
CLI scans and two-way profiles, including their initial download, stay strict.

## Safety

Check listing completeness, identity, names, ownership, ancestry, trash state
and document path reservations before considering a skip. Keep the existing
Docs, Sheets and Slides handling. Leave other Google-native files and shortcuts
in Drive. Skip ordinary files when download capability, type, size, version
or checksum is unavailable. Actual transfer and verification failures still
stop the attempt.

A skipped file can retain a tracked copy only at the same path with the same
Drive identity. Verify local content against the saved baseline and leave that
baseline unchanged. A skipped item cannot verify a pending download, authorize
a move or establish absence. Recheck the item on each scan. Require a clean
download-only reconciliation before switching a profile with skips to two-way.

## Visibility

Save relative paths and fixed reason codes in private profile state during
preparation and at the end of file reconciliation. Keep the previous warning
on an incomplete scan. The warning list conveys no authority for planning.
Use the fresh scan's in-memory identities for that. Keep paths out of daemon
status JSON, tray output and diagnostic exports. Show the count and an
expandable list on Home, independently of routine unchanged-file history.
