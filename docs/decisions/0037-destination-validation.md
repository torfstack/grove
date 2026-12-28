# Use exact local names and journal probe links before creation

[GROV-25](../spec/000038-destination-validation-design.md) uses the current
local scan as evidence that the full set of remote and baseline paths
coexists with the required types. Any mismatch triggers the whole probe.
A fresh publication check still runs before work. Move checks remain
separate. No scan result carries over to another attempt.

For each group of at most 64 file names, create one empty probe exclusively.
Save its device and inode for all intended links before linking. The group
size limits links per inode. If linking fails, try exclusive creation with
its own identity record. Directories continue to use individual records.
[Recovery](0003-incremental-download-recovery.md) tolerates absent names
and preserves unexpected identities, nonempty files and unowned entries.

Compact JSON reduces CPU time and bytes per profile save. Preserve atomic
replacement, file and directory sync and the existing schema.
