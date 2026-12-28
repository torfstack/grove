# Google documents implementation

Follow [spec 50](../spec/000050-google-documents-design.md).

1. Separate supported native entries during remote traversal. Guard tracked identities, names and parent deletion.
2. Reserve a local collection outside ordinary scanning. Publish complete files without replacement and preserve prior revisions.
3. Persist export preferences under the profile lock. Fetch bounded exports and recheck identity and version.
4. Exercise links, formats, failure, exclusions, rename, edits, deletion and retries with isolated profiles. Run lint, offline and race checks.
