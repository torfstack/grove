# Linux XDG Paths Implementation Plan

> Use superpowers:executing-plans for inline execution.

**Goal** — Resolve Linux configuration and state consistently and place new desktop profiles under the state directory.

**Spec** — [000020](../spec/000020-linux-xdg-paths-design.md). [Issue #38](https://github.com/torfstack/grove/issues/38).

## Tasks

1. Add `internal/userpaths` with `ConfigHome()` and `StateHome()`. Table-test Linux fallback for unset, empty and relative values and absolute overrides. Route the auth default and sync-engine registry default through it. Preserve existing non-Linux behavior.
2. Add profile and registry paths to the desktop setup record. Resolve them before preparing a new profile and pass the saved values on reopen or retry. Reject legacy records and unclaimed state. Test changing the default state directory during an interrupted setup and after preparation.
3. Write the saved absolute registry directory into desktop daemon JSON. Load and validate it in the daemon and use it in the shared sync-engine service. Accept optional `registry_dir` for explicitly configured daemons. Verify the generated service's effective config matches both paths. Use `%E` in the generic user template and keep the exact generated desktop config path.
4. Verify custom paths, rejection without mutation, and the actual user-manager fixture. Run pinned format, lint, offline and race checks and the native Linux build. Update guides and status. Publish, obtain one completed CodeRabbit review, address findings, and merge after fresh CI.
