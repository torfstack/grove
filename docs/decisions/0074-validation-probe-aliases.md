# Clean up colliding validation names in creation order

[GROV-161](https://torfstack.atlassian.net/browse/GROV-161) reproduced a
stuck validation directory on a Mac volume where two different Drive names
resolve to the same directory entry. Reverse lexical cleanup could encounter
the unsuccessful name first. That name had no recorded identity or the
identity of a different hard-link group. Grove correctly refused to remove
it but could never reach the name that owned the entry.

Remove deeper paths first so parents are empty. At each depth, process
directories before files, then use ascending path order within each kind.
This matches how the validation probe creates siblings. The original name
must still pass all type, content and identity checks. Once it is removed,
its unsuccessful alias is absent. Any unexpected entry still blocks cleanup.
The collision still rejects the sync and the user must choose distinct names.
