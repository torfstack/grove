# Two-way sync for selected folders

[GROV-6](https://torfstack.atlassian.net/browse/GROV-6) extends [folder selection](000016-selective-folder-sync-design.md).

Desktop setup offers either direction with either scope. Require read-write
authorization and successful initial download before starting two-way sync.
Settings may change folders under the existing writer lease. Block changes
during recovery or conflicts. Keep the saved direction across restarts.

Verify ownership, unique ancestry and selected Drive IDs on each scan.
Include structural parents for traversal. Restrict creates and edits to
descendants of populated selections. Preserve excluded files and baselines.
A newly visible untracked Drive file downloads if its path is free. A new
local file inside the selection uploads. A moved or missing tracked Drive
identity, incomplete listing or missing selected root blocks writes.

A local move out of scope is indistinguishable from deletion. Require an
explicit choice for every missing tracked descendant. Recheck the reviewed
tree before Trash. Keep existing content conflict choices, revision-bound
recovery and local writer exclusion.

After adding a subtree or restoring full scope, reconcile by download first.
Restore eligible missing retained files. Stop on local edits or collisions.
Only a successful durable completion allows a later upload attempt.
