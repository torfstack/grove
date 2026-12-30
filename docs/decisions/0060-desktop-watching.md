# Linux desktop file watching

The user requested local watching in desktop mode in [GROV-149](https://torfstack.atlassian.net/browse/GROV-149). This extends [decision 11](0011-local-watching.md) to desktop accounts.

The implementation offers an opt-in switch per two-way account. Download-only accounts cannot upload edits, so returning to download only clears the switch. Remote polling settings stay separate.

The desktop scheduler owns the native reader and checks its bounded mailbox on the existing one-second settings tick. This keeps the settings lease, manual requests, activity, bandwidth limits and notifications on the same path for every attempt. Starting a watch runs a full scan to cover the registration window. Subsequent event scans preserve the periodic deadline. Pause releases watches and resume registers them before scanning. Failure stops the service visibly. Users can disable watching on a verified failed or inactive service before retrying.
