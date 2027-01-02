# Verify the macOS Companion daemon

[GROV-154](https://torfstack.atlassian.net/browse/GROV-154) implements
the [manual loading policy](0015-macos-desktop-integration.md) for the
Companion backend. The preview remains isolated.

## Files and recovery

Resolve the helper from `Contents/Helpers/groved` in the same bundle.
Use `~/Library/Application Support/Grove` for account directories,
`State`, daemon configurations and runtime LaunchAgents. Keep a separate
private copy in `~/Library/LaunchAgents` only with explicit login opt-in.
Stage files privately and link them into place without replacing existing
files. Retry can resume after profile preparation or configuration creation.
Reject a different binding, redirected path or changed agent.

An unloaded service leaves initial setup prepared. After checking the
helper, configuration and plist, the operator can load the runtime job
for the first account with the following command and retry setup.

```sh
launchctl bootstrap "gui/$(id -u)" "$HOME/Library/Application Support/Grove/LaunchAgents/com.torfstack.groved.desktop.plist"
```

The second account uses `desktop2`. Never bootstrap a job to resolve an
ambiguous status or an occupied profile. Retry may kickstart an already
loaded, verified stopped job. The daemon still takes the exclusive profile
lease before accessing sync state.

## Ownership and shutdown

The desktop controller checks the launchd target, program, arguments,
private plist, configuration and daemon lease. Darwin flock probes cannot
identify the holder. A desktop daemon holds an additional POSIX write lock
on `desktop-owner.lock` within the lifetime of the daemon lease. Require
the kernel-reported owner to match the job PID before reporting active or
requesting termination. Keep this lock separate because closing another
descriptor for the same inode releases a process's POSIX locks.

In native tests immediate bootout left a paused record behind. Send
SIGTERM through launchctl to the verified service target, wait for the
verified stopped job and released lease, then boot out that target.
Confirm unloading before reporting success. If interrupted after termination,
retry Stop to verify and unload the stopped job without another signal. Do not force-kill or automatically reload it.
