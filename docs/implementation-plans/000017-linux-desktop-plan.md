# Linux Desktop Implementation Plan

> Use superpowers:executing-plans for inline execution or superpowers:subagent-driven-development for delegated execution.

**Goal** — Provide a Linux desktop wizard for initial download sync and a status window for a systemd-managed profile.

**Architecture** — A Linux Wails command calls a Go setup coordinator. The coordinator shares engine and authentication operations with the CLI and installs a user-service instance from the existing template contract.

**Stack** — Go 1.27.2, Wails v3, GTK4/WebKitGTK 6.0, embedded HTML, CSS and JavaScript, and systemd user services.

**Spec** — [000017](../spec/000017-linux-desktop-design.md). Tracking issue [#32](https://github.com/torfstack/grove/issues/32).

## Execution notes

Implemented inline. The desktop uses Wails v3.1.0 and installs a per-instance
unit derived from the packaged template, with absolute daemon and config
paths. The background owner is checked using the loaded unit properties,
the running process, and the profile lease. The folder picker revalidates
reviewed choices before preparation and requires a fresh root decision if a
previous root disappears.

The separate native UI and real-user-manager checks cover initial window
rendering and two completed fake-provider daemon cycles, respectively. The
combined authenticated window-to-daemon test remains pending explicit
live test enablement.

## Constraints

- Use upstream main at or after 08bc983. Partial selection is download-only.
- Keep token payloads in Go and use owned private filesystem records outside Git.
- Keep the base Go suite independent of GTK/WebKit. Build the Wails command with Linux and an explicit desktop build tag. Pin Wails to a published Go module release whose native build passes.
- Continue sync independently of the desktop window. Live Drive verification requires explicit enablement.

## Review focus

- Browser cancellation leaves the sign-in page retryable.
- A failed listing leaves reviewed selections intact and blocks setup until discovery succeeds.
- Duplicate names or stale selection IDs cannot select a different folder.
- Concurrent setup and interrupted initial population use a single binding and writer.
- An existing foreign service, unit config, or destination is never adopted implicitly.

## Task 1 — Shared setup operations

- [x] Add fake-provider tests for root alias resolution, paginated discovery, stale selection IDs, overlapping selection normalization and persistence before first transfer.
- [x] Add an engine initialization entry point accepting existing sync options. Factor the CLI's initialization path so setup uses the same canonical paths, selection validation, binding and private state writes. Acquire the daemon lease before the profile lock for desktop initialization.
- [x] Test repeating initialization with identical settings and rejecting a different root, destination, token or selection. Verify interrupted population is recoverable by the daemon using saved state.
- [x] Run the sync engine, CLI and daemon offline and race checks.

## Task 2 — Setup coordinator and systemd

- [x] In `internal/desktop`, implement setup stages for sign-in, browse, review, profile preparation, service setup and status. Reuse `auth.Service`, `auth.OpenSession`, `syncengine.Service.DiscoverFolders` and `daemon.Inspect`. Use an existing Google desktop OAuth client JSON supplied by the user or distributor. Keep the token in the private profile configuration area.
- [x] Expose methods for sign-in, browse, prepare and status. Validate frontend inputs and translate errors into a safe step and a retryable message. A failed operation preserves review state.
- [x] Use a single reserved desktop instance with an atomic private setup record. Record the intended binding before writing artifacts. Use the existing packaged systemd template and a per-instance override pointing at the verified absolute config as needed. Reload the user manager, verify the loaded instance/config before control, start, observe, and apply confirmed login enablement. Reject foreign files and loaded instances before changes.
- [x] Test cancellation, concurrent setup, selection errors, and retries after each durable stage. Test both login choices, manager errors, stale or mismatched unit identity, and reopening an existing desktop setup.
- [x] Run coordinator and service tests under the race detector.

## Task 3 — Wails window

- [x] Add the Linux command under `cmd/grove-desktop` and embed local assets. Use native dialogs for the OAuth client file and destination. Use the system browser for sign-in. Expose the coordinator's narrow operations through Wails bindings and keep the window on embedded content.
- [x] Implement sign-in, hierarchical folder browsing, root and subtree choices, destination, review with login preference, and status with retry feedback. Use keyboard-operable controls and render Drive names as text. Closing the window cancels transient UI work and leaves systemd ownership intact.
- [x] Add a pinned native desktop build task and document dependencies, launch, and required user-service assets. Verify default and desktop-tag Go builds independently.

## Task 4 — End-to-end acceptance

- [x] Exercise selective setup with a fake provider and verify excluded siblings remain untouched. Separately verify two daemon cycles with a real disposable user-service instance.
- [x] Verify the initial Sway window without a tray watcher, startup recovery and reopening in coordinator tests, and both login choices with the real manager.
- [ ] In one Sway UI acceptance sequence, start sync, close the window, observe another sync cycle, reopen the window and verify status. Verify both login choices through the UI.
- [ ] Run explicitly enabled dedicated-account UI acceptance with owned remote fixtures and disposable local paths. Verify only selected content is downloaded.
- [x] Run pinned formatting, lint, offline and race suites and desktop build. Record actual verification and limits in project status.
