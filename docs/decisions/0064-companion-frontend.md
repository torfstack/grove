# Build the Companion with Svelte and Bun

Accepted 2026-12-31 for [the Linux Companion](../spec/000058-companion-design.md).

The growing set of pages, settings and asynchronous status updates made
a single DOM script difficult to change safely. Svelte 5 components own
the page structure and reactive lists. Strict TypeScript describes the
Wails calls, snapshots and workflows. Keep plain CSS and existing WebKit
focus, form validation and scrolling behavior. Go retains responsibility
for credentials, sync and native integration.

Use the Bun version in mise for locked installs and to run Vite, ESLint
and Svelte Check. Isolated installs keep transitive Go sources out of Go
package discovery. No Node or npm installation is required.

Commit the Vite browser bundle so Go builds and offline distribution
packaging can embed it without a frontend toolchain. This adds a generated
diff to frontend changes. CI rebuilds and checks for drift. Keep the Wails
runtime external and compile the packaged test driver through a separate
entry point into a disposable directory.
