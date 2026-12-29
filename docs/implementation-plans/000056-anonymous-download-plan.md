# Reduce journal writes during initial downloads

Follow [spec 56](../spec/000056-anonymous-download-design.md).

1. Share byte validation and file sync between staging modes. Add Linux anonymous staging and no-replace linking for eligible initial files.
2. Persist verified identity and content before linking. Sync the destination directory before committing completion. Exercise both crash boundaries, unsupported operations, changed files, cancellation and write failures.
3. Compare disk-backed timings and flush counts with the earlier benchmark. Verify live downloads, replacement, idle behavior and cleanup. Run offline tests and race checks.
