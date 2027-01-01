# Shared folder access on Linux

[Issue #199](https://github.com/torfstack/grove/issues/199) extends
[decision 66](0066-shared-folder-shortcuts.md). The user approved online
access, one offline copy per target and explicit two-way sync. This replaces
the earlier prohibition on duplicate shortcuts and shared uploads.

## One target per profile

A desktop scan reserves each in-scope folder shortcut before personal sync
planning. The first path is the primary. Publish a marked directory without
downloading contents. Additional shortcuts to that target use relative
symbolic links to the verified primary. Never replace an unrelated local
item, traverse an arbitrary link or adopt a different target by name.
Missing shortcuts retain their reservations. If the primary is unavailable,
its other paths cannot transfer consent. Keep decision 66's traversal,
storage and recovery limits.

Home opens the validated shortcut through Google Drive in the browser.
There is no on-demand filesystem. Actions carry opaque keys and the active
connection. File managers recheck the account, registration and marked
directory identity. They can request downloads but cannot grant write access.

## Per-folder write boundary

Keep offline starts in download-only mode. Enabling uploads requires a
separate confirmation, a complete clean local baseline and verified access
to add children. Request the full Drive scope if needed and verify the
original account. The personal mode does not change. Stopping sync or
changing selection or ignore rules clears shared write consent.

Run the shared planner under the existing profile lock. It can add files
and directories and update ordinary file content. It cannot move or trash
Drive entries. Check the original shortcut, its ancestors, the target,
parents, revision and Drive capabilities before sending changes. The child
journal uses the profile's durable staging and revision capture. Preserve
the same ownership across an edit, including another owner's files. A
create must carry the allocated identity and operation marker. Never
repeat an uncertain write based on an absent listing.

Leave divergent edits alone. A competing revision during upload pauses the
folder for review in Drive. Stop uploads and acknowledge the exact conflict
to resume downloads. Check the private copies, local baseline and retained
Drive revisions before clearing the conflict. Keep uploads off until the
user approves them again. As with personal uploads, Drive cannot guarantee
an atomic conditional update and keeping revisions consumes Drive storage.
