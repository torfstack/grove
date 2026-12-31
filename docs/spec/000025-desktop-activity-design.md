# Recent file activity

[GROV-12](https://torfstack.atlassian.net/browse/GROV-12) adds a read-only activity view to Linux desktop profiles. Show newest entries first with local timestamps, relative paths, operation types and outcomes. Allow independent or combined filtering by outcome and direction. Keep the view available while the service is stopped.

Report uploads, downloads, moves, Trash, conflict checks, metadata checks, unchanged files and recovery. Mark operations pending before execution and completed only after success. Distinguish cancellation and abandoned work from failure. Describe known causes using fixed messages. Recovery can clean up an interrupted operation without transferring a file, so display it separately.

Hide skipped checks for unchanged files and metadata-only changes by default. Apply the account preference before selecting the three most recent changes, filtering and counting. Identify conflict skips with text and a subtle red background in both views.

Keep at most 160 operations and the latest unchanged checks for 40 distinct paths across restarts. Store history privately per profile. Never include remote identifiers, contents, raw errors or credentials. A missing or unreadable history must have no effect on sync or recovery. Errors before any file operation remain on the main status screen.
