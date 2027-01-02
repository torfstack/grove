# Removing a Mac Companion account

Implemented for [GROV-158](https://torfstack.atlassian.net/browse/GROV-158).

Use the existing desktop disconnect and [reset](0063-desktop-reset.md)
workflow with a separate [launchd manager](0069-macos-desktop-agent.md)
for each numbered account. Keep the two windows independent so opening
the second account never replaces the first account’s active connection.

On both disconnect and reset, stop the verified job and disable login.
Under the daemon lease, check that the job is unloaded and record the
pending action before removing the runtime plist, then its configuration.
Removing the plist first prevents manual loading from a stale plist
after configuration removal. Retry tolerates missing files in that order and
refuses conflicting ownership or an active writer.

Clear only the selected connection’s credential. Disconnect preserves
history and the folder reservation. Reset retires the reviewed profile and
releases its reservation. Neither operation traverses the synced folder
to delete files. A new generation invalidates stale confirmations.
