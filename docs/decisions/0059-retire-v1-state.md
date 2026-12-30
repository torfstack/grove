# Retire version-1 sync state

Accepted for [issue #155](https://github.com/torfstack/grove/issues/155).
This supersedes the version-1 migration requirement in [decision 3](0003-incremental-download-recovery.md).

During pre-release, reject version-1 sync state before recovery and leave
the profile intact. Removing the migration also removes the exceptions
that allowed temporary downloads and validation probes to be deleted
without recorded file identities.

New downloads still create version-2 profiles. Enabling two-way sync on
a populated profile still requires the version-3 transition. Both formats
need interruption recovery. The desktop validates its own setup format
independently and refuses to replace an unrecognized setup.
