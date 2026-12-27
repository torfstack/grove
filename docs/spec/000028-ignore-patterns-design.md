# Profile ignore patterns

[GROV-15](https://torfstack.atlassian.net/browse/GROV-15) extends
[selected-folder sync](000027-selected-writes-design.md) for populated profiles.

Offer an editor under Linux desktop Settings. Use the [documented syntax](../../README.md#ignore-patterns).
Load saved rules, reject invalid lines, preview the sorted union of relative
local and Drive matches within the current scope and collapse each matching
directory. Require a new preview after an edit or changed matching paths.

Filter before reading file contents. Maintain folder selection by Drive ID.
Reject patterns that hide a selected root or a structural parent. Preserve
excluded baselines across restarts, scope edits and both directions. Block
ambiguous type changes, structural moves and folder deletions with active
rules. Always confirm missing tracked files before Trash with active rules.

Serialize edits with sync and reject stale revisions, conflicts and recovery.
After removing a rule, verify by download before enabling uploads. Preserve
both copies on divergent edits. Restore missing retained files only from
verified identities. Cover these cases with offline tests.
