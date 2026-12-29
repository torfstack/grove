# Concurrent initial download verification

[Issue 85](https://github.com/torfstack/grove/issues/85) extends [initial media overlap](000042-initial-media-design.md). Measure 4, 8, 16 and 32 simultaneous reads against the same 101-file fixture. Target under five seconds without dropping any [post-transfer checks](000008-download-metadata-version-design.md). Measure larger flat trees offline.

Each worker may fetch metadata only after its media transfer. Keep the existing 4 MiB payload budget and one ordered publisher. Reject changed remote files, recheck delayed observations, and never reuse speculative results for recovery, replacement or unrelated operations. Errors must leave the journal resumable. Cancel and join all workers on exit.
