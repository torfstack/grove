# Keep selected shared folders at their shortcut locations

[Issue #197](https://github.com/torfstack/grove/issues/197) adds an opt-in
exception to [skipped downloads](0065-skipped-downloads.md). The user chose
to keep offline copies at the shortcut path in the existing destination.
This supersedes the proposed sibling layout in the
[Companion design](../spec/000058-companion-design.md#storage-and-shared-items)
for these shortcuts only. General browsing of shared content remains a proposal.

## Boundaries

Review lists folder shortcuts in the selected My Drive scope. Enabling one
requires the same account, shortcut, path and target plus a fresh check for
a shared folder owned by another My Drive account. Keep the target resource
key in memory for the traversal. Never follow a second shortcut. Reject
duplicate targets, overlaps and occupied paths.

Reserve the path in profile state before creating anything. Exclude it from
local sync planning, including after stopping. Protect its ancestors from
moves and Trash. A private marker and directory identity detect replacement
or moving a folder into writable scope. Keep the existing single writer.
Initialize the marker inside a reserved staging directory and publish with
a no-replace rename. Save the staging identity first so either side of the
rename is recoverable. Verify any published download and restore unpublished
replacements locally before checking access again.

A separate download baseline and journal inside the profile let the engine
reuse verified publication and replacement with a read-only Drive adapter.
Revalidate the file, ancestors, shortcut and target before publishing media.
No shared item can authorize a cloud write, local move or local deletion.

## Limits and failure behavior

Use conservative initial limits of 500 MB per file and 5 GB of tracked
downloads per folder including retained files. Bound traversal to 10,000
items and 100 levels. The broader storage proposal, including disk space
reservations and per-file overrides, remains open. Leave unsupported files
online. Preserve local edits and missing paths. Mark changes or inaccessible
folders on Home and retry on subsequent syncs. Never replace a folder based
on a matching name alone. An ambiguous collision blocks sync. Stopping keeps
the copies and reservation. Recovery must finish before stopping or changing
the folder selection.
