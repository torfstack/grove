# Google documents in a sync destination

[GROV-35](https://torfstack.atlassian.net/browse/GROV-35) covers owned Docs, Sheets and Slides in the selected, unignored scope. Provide browser links by default and optional per-profile PDF or Office copies. Preserve prior versions, renamed items and local edits. Never upload, overwrite or delete a native document or its local representations. Fail closed on unsafe identities, ambiguous paths, incomplete listings and folder trash containing documents.

Use a separate local collection inside the destination. A shortcut contains a fixed HTTPS Google editor URL and no authorization data. Keep exports within the [Drive export limit](https://developers.google.com/workspace/drive/api/reference/rest/v3/files/export) and [supported formats](https://developers.google.com/workspace/drive/api/guides/ref-export-formats). Keep the link usable if export fails. Verify behavior with fixture HTTP responses and filesystem checks.
