# Local desktop activity history

Use a private, atomically replaced `activity.json` in the desktop profile. Keep the recovery journal authoritative. A failed history write may leave a gap and cannot fail an operation. Standalone CLI and daemon runs keep their existing behavior.

The active writer records a pending operation and its result under the existing profile lock. A pending record without a profile lock holder represents an interrupted operation with an unknown final result. Readers never alter the history. The next writer retires stale pending entries. Batch unchanged-file checks separately so a large no-change scan does not displace transfers or cause a disk write per unchanged file.

Keep relative paths out of daemon status, CLI output and the tray. The desktop reads only validated history fields and presents fixed descriptions for known errors.
