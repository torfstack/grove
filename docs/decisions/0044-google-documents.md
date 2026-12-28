# Google document links and snapshots

Implementation choice for [GROV-35](../spec/000050-google-documents-design.md). This extends the binary-only scope of [decision 2](0002-initial-download-and-fixtures.md).

The selected Drive tree can contain owned Docs, Sheets and Slides. The ordinary planner requires binary checksums and treats missing local entries as potential deletion requests. Keep native objects in a separate snapshot list. Reject collisions with tracked identities and local paths. Recheck the list before trashing a parent. Keep unsupported Google types and duplicate siblings blocked.

Reserve a flat, local-only folder named `Grove Documents` at the destination root. A short digest of identity and remote path distinguishes equal titles in different folders. The title is bounded so that even a long multibyte name leaves room for the version and extension. A hidden marker identifies the collection and blocks ordinary scanning if the whole collection moves. An empty directory can resume initialization. An occupied, unmarked directory requires manual review.

Links use fixed HTTPS editor routes with restricted ID characters. Never put access tokens, provider-supplied HTML or document titles in the markup. Exports share the client's redirect and bandwidth controls. Validate identity, version, name, parent, ownership and download permission again after transfer. Publish staged files by linking without replacement. An interrupted write may leave a hidden stage inside the collection. A retry regenerates a missing final file.

Keep previous snapshots and links through renames, exclusions and remote removal. The tradeoff is disk usage and potentially stale copies. Files inside the collection never participate in two-way sync. Moving a file out into the ordinary tree makes it an ordinary file. Users manage retention. Export failure reports a sync error after ordinary work has completed and leaves the link available.
