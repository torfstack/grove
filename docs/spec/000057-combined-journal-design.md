# Combine adjacent initial download records

[Issue 97](https://github.com/torfstack/grove/issues/97) extends [anonymous staging](000056-anonymous-download-design.md). Reduce durable profile replacements for consecutive small downloads without allowing a published file to lose its recovery record.

Keep one ordered writer, one pending identity, remote freshness and revision checks, file and directory syncs and no-replace publication. Commit completion separately at the end of a run of eligible files and before a stalled read. Preserve the last recoverable state on cancellation, validation failure, or ambiguous save failure. Keep the existing profile format and named staging path.
