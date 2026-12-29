# Anonymous initial downloads on Linux

[Issue 95](https://github.com/torfstack/grove/issues/95) follows the [storage measurements](000055-initial-storage-design.md). Reduce journal writes for initial, append-only downloads of files up to 1 MiB on Linux. Keep a single ordered writer, bounded memory, remote verification, local hashing, no-replace publication and durable recovery.

Before publication a process exit must leave no visible anonymous stage. Once published, recovery must recognize only the recorded identity and verified bytes. Preserve edits and unrelated files. Support ordinary named staging on filesystems without the required operations. Keep replacement, restoration, large file and two-way paths unchanged.
