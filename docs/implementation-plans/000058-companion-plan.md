# Grove Companion Phase 1 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Let a Linux user check the last sync, open their folder, find recent transfers and change settings safely in one compact window.

**Architecture:** Keep the existing desktop process per account, Wails bridge and daemon scheduler. Go verifies connections and authorizes operations. The webview renders observations and owns navigation and unsaved form state.

**Tech Stack:** Existing pinned Go, Wails, WebKitGTK, HTML, CSS, ES modules and Python/Chromium fixture.

**Spec:** [000058 Companion design](../spec/000058-companion-design.md) · [Decision 62](../decisions/0062-companion.md)

## Global Constraints

- Start from the approved design commit. Create or reuse a GitHub tracking issue and a dedicated implementation branch. Preserve unrelated work.
- Deliver the everyday window and Settings. Preserve existing onboarding, conflict review, tray, notification and file manager behavior. Plan stages 2–5 separately. Omit storage, sharing and file inspection placeholders.
- Target 460 × 560 logical pixels, minimum 420 × 440. Support larger windows, keyboard navigation, long paths, dark mode and reduced motion.
- Retain one writer, existing setup and settings locks, engine safety checks and account isolation. No new persisted state, OAuth scopes, polling timers or live account access.
- Use synthetic data. Never log account identifiers, paths, credentials or file contents. Keep text from files and services out of HTML parsing.
- Each task starts with failing tests, ends with green focused checks and commits only its named changes. Preserve all existing behavioral assertions and quality gates.

## Review Focus

1. A past successful sync survives a service outage. The header must show the outage.
2. A delayed response arrives after navigation or account replacement. It cannot reveal old files or steal focus.
3. A destination becomes a symlink or belongs to a replaced connection. Open folder must refuse it.
4. The service stops during an edit. Keep the last verified value and make the recovery route available.
5. A selected folder disappears during review. Never silently broaden the selection or apply an obsolete draft.

---

## File map and verification

Paths below are relative to the repository. UI files are under
`cmd/grove-desktop/assets/`. Keep Wails calls and navigation in `app.js`,
DOM structure in `index.html`, layout in `style.css`, presentation rules in
new `companion.js` and settings state in new `preferences.js`.
Add each module to the asset copy list in `tests/desktop/check.py` when introduced.
Use the existing `tests/desktop/fixture.js` mock bridge, `check`, `click` and
`settle`. Run each named browser case from `checkDesktop()`.

Run `mise run test-ui` for browser cases and `mise run test-desktop` for Go
cases. First verify the named missing behavior fails, then rerun the same
command after implementation. Expect PASS for every viewport and successful
Go package results. The existing baseline covers 420 and 760 pixels, plus
760 dark with reduced motion. Keep those runs.

## Task 1 — Compact home and truthful status

**Files:** UI shell, `companion.js`, `cmd/grove-desktop/session.go`,
`tests/desktop/check.py`, `tests/desktop/fixture.js`.

**Interfaces:** Consume `Desktop.Status(ctx)` and the existing `syncState`
priorities. Export `homeStatus(view, nowMs)` returning
`{headline, summary, tone, running}` from `companion.js`. Pass time explicitly.

- [x] Add 420 × 440 and 460 × 560 iframe cases alongside the current 900-pixel-high checks. Keep unique URLs and Chromium profiles. Add `checkHomeStatus()` with a fixed UTC clock and the following assertions.

```js
check(homeStatus(healthy, now).headline === "Synced 2 min ago", "completed attempt")
check(homeStatus(stopped, now).headline === "Service stopped", "old success")
check(!homeStatus(unverified, now).headline.startsWith("Synced"), "unknown owner")
check(homeStatus(recovering, now).headline === "Recovery pending", "conflict also present")
```

- [x] Run the browser cases and confirm the missing compact status fails.
- [x] Move presentation decisions out of `status()`. Require ready stage, active owner and service, verified populated profile, waiting phase, completed outcome and valid nonfuture finish time for success. Suppress success on errors, queues, pauses, conflicts, recovery or overdue next checks. Keep absolute timestamps, counts and diagnostics in expandable details. Show scanning before pending counts exist.
- [x] Change `desktopSession.attach` to the target dimensions. Use a single column, paired pines, healthy landscape and visible issue action. Keep secondary issues accessible. Preserve the existing status event, focus and refresh guards. Keep old controls reachable while later tasks migrate them.
- [x] Run both focused checks. Assert no horizontal overflow and the primary action inside the initial viewport, including with a long destination. Exercise setup, paused, syncing, failed, unavailable and conflict states.
- [x] Commit as `Present verified sync status in the compact Companion`.

## Task 2 — Local identity and Open folder

**Files:** `internal/desktop/setup.go`, new `internal/desktop/companion_linux.go`
and `companion_linux_test.go`, `cmd/grove-desktop/main.go`, new
`cmd/grove-desktop/folder_test.go`, UI shell and browser fixture.

**Interfaces:** Add `Status.ConnectionKey string` and `Status.OtherConfigured bool`.
Use the existing `connectionKey(saved)` in Go. Add
`(*Desktop).OpenFolder(ctx context.Context, key string) error` backed by
`(*Setup).OpenFolder(ctx context.Context, key string, open func(context.Context, string) error) error`.

- [x] Add `TestOpenFolderBinding` with an injected recorder. Assert `len(opened) == 1 && opened[0] == destination` for a verified root. Assert an error and zero calls for empty or stale keys, partial setup, disconnect, registry mismatch, missing directories and symlink replacement. Use a path with spaces. Add `TestOtherConfigured` for both account numbers, absent and unreadable sibling records.
- [x] Run the Go cases and confirm the missing methods fail.
- [x] Derive the key from the same prepared record as status for Activity, including service setup. Require a completed, connected record for opening folders or changing settings. Use local sibling setup metadata only. If uncertain, show the numbered identity conservatively. Preserve numbered native titles. Avoid calling `Account()` or `Folders()` on each poll because they can contact Drive.
- [x] Under the setup lock, recheck the key, registered profile binding, canonical non-symlink directory and current destination immediately before dispatch. Reuse validation from `files_linux.go` where applicable. Open only the verified absolute directory through Linux `xdg-open` with one argument and no shell. Handle launch errors without leaking paths. Test the launcher with a disposable stub.
- [x] Add `checkFolderAction()` to assert `openRequests.length === 1 && openRequests[0] === view.ConnectionKey`. Render the local folder, direction and one-click Open folder. Use a short label with an accessible full path. Show Account 1 or 2 in the header when appropriate. Keep the other-account action under Settings.
- [x] Run both checks. Commit as `Open the verified folder for the displayed account`.

## Task 3 — Recent changes and full Activity

**Files:** UI shell, `companion.js`, browser fixture, `cmd/grove-desktop/main.go`,
`internal/desktop/companion_linux.go` and `companion_linux_test.go`.

**Interfaces:** Export `visibleActivity(rows, showUnchanged)` in `companion.js`.
Reuse the Activity response order and description maps. Implement
`refreshRecent(revisionAtRequest, connectionKey)` in `app.js`. Route both views
through `(*Desktop).Activity(key string) ([]syncengine.Activity, error)` and
`(*Setup).ActivityForConnection(key string) ([]syncengine.Activity, error)`.

- [x] Add `checkRecentChanges()` with an unchanged check, a metadata skip, a failed upload and multiple completed operations. Assert `recent.length === 3` after filtering and `recent[0].path === "metadata.txt"` with that fixture order. Distinguish an empty response from rejection.
- [x] Delay Activity, navigate into Settings, then release the response. Assert `document.activeElement === focusedControl`. Repeat across a changed connection and assert `!document.body.textContent.includes("old-account.pdf")`.
- [x] Add `TestActivityForConnection` asserting `err != nil && len(rows) == 0` for blank, disconnected and replaced keys. Run both focused checks and verify the expected failures.
- [x] Read the record once, require prepared state and matching key, then call `syncengine.RecentActivity(saved.ProfileDir)` with that record. Do not fetch a second record to resolve the path. Pass the displayed key in both fixture and real calls.
- [x] Filter before taking three records. Render text safely, with direction, result, relative time and a keyboard-accessible detail disclosure. Keep full Activity filters independent. Use the existing refresh cycle, limit to one in-flight preview and discard stale replies by page, revision and connection. Clear both activity caches on connection change or disconnect. A read failure cannot change the sync headline.
- [x] Run both focused checks including the existing filter counts. Commit as `Show recent changes without disturbing navigation`.

## Task 4 — Settings navigation and service availability

**Files:** UI shell, new `preferences.js`, browser fixture and runner.

**Interfaces:** Export `settingsAccess(view)` returning `{inspect, edit, reason}`
and `settingsSummary(view)` returning labeled rows. Use
`showSettings(section, view)` in `app.js` for navigation and focus restoration.

- [x] Add `checkSettingsAccess()`. Preserve the existing assertions hiding unsafe `settings-open` and sync controls when service ownership is unavailable. Show a read-only `preferences-open` in the same position only when editing is unavailable for a configured account. Assert `!el("preferences-open").hidden` and `el("interval-save").disabled` after opening it with a stopped service. Assert no Change call. Retain the existing Retry and watching repair paths.
- [x] Run the browser cases and confirm inspection is missing.
- [x] Replace the flat form with summary rows for Account, My Drive, Schedule and startup, Bandwidth, Activity and exclusions, Help and diagnostics. Reuse existing editors and account confirmation. Keep one visible Settings entry, with the original edit route available only when authorized. Never duplicate DOM IDs. Load identity or folder listings only on demand.
- [x] Add Back, correct heading focus and return focus to the originating row. Preserve all existing test assertions by navigating into the corresponding section before interacting. Test custom seconds, Unlimited per direction, unchanged checks, both account windows, diagnostics export and repair after restart.
- [x] Run browser checks. Commit as `Group preferences and retain read-only access during outages`.

## Task 5 — Safe settings changes

**Files:** UI shell, `preferences.js`, browser fixture, `cmd/grove-desktop/main.go`,
`internal/desktop/settings_linux.go`, `internal/desktop/companion_linux_test.go`.

**Interfaces:** Add `(*Setup).ChangeForConnection(ctx context.Context, key string, c Change) error`.
Set private `expectedConnection` before delegating to `Setup.Change`. Require a nonempty
key for the Wails `(*Desktop).Change(ctx context.Context, key string, c desktop.Change) error`
entry point. Update every webview Change call and its fixture together, including
sync controls, reauthorization, restoration and conflict confirmation. Retain
the key from the reviewed screen, never substitute a newer key at submission.
Keep non-Wails callers and existing action semantics intact.

- [x] Add `TestChangeForConnection` rejecting empty and replaced keys without changing saved settings. Add `checkSettingsDrafts()` covering Cancel, rejected saves, disappearing selections, expired previews and stopping the service mid-edit. Assert `changes.length === 0` on Cancel or invalid review, and `changes.length === 1` on double activation of a valid save. Verify failed writes preserve the previous setting and stale keys cannot resolve a conflict on another connection.
- [x] Run both focused checks and confirm failures.
- [x] Apply individual login, watching and activity changes with pending feedback, then refetch verified settings in place. On failure restore verified values or mark unknown and offer retry. Keep positive custom seconds, common intervals, explicit Unlimited and paired bandwidth Save. Disable duplicate submission.
- [x] Review direction and folders separately. Show retained and newly included paths, whole-root intent, upload consequences and consent. Refuse an empty partial selection. Re-read `Folders()` for review and compare selected IDs, paths and scope against the draft baseline. Abort on missing or changed entries. Preserve engine validation under the settings lease and invalidate ignore previews on edits. Keep existing conflict, recovery and write-grant guards.
- [x] Run both checks. Commit as `Review settings changes against the current account`.

## Task 6 — Acceptance and handoff

**Files:** `tests/desktop/check.py`, `tests/desktop/fixture.js`, `docs/status.png`,
`docs/DESKTOP.md`, `docs/TESTBED.md`, `docs/STATUS.md` and affected README captions.

- [x] Add `checkCompanionJourney()` for finding a recent upload, opening the folder once, inspecting exact times, canceling a scope edit and returning home. Assert `document.documentElement.scrollWidth <= innerWidth` at each step. Reproduce clipping with enlarged text before adjusting layout.
- [x] Freeze the synthetic screenshot clock against the fixture timestamps. Capture the 460 × 560 viewport using an exact-size iframe if Chromium clamps the top-level width. Run `mise run screenshots` and inspect the resulting images. Keep the existing sign-in coverage.
- [x] Verify keyboard-only operation, light and dark themes, reduced motion, scaled text, single and dual accounts, and tray reopening in an isolated Linux graphical session with synthetic data. Use a temporary tagged build rather than restarting host development daemons. Record native gaps explicitly.
- [x] Update the guides, acceptance evidence and status. Run `mise run fmt`, `mise run lint`, `mise run lint-desktop`, `mise run test`, `mise run test-race`, `mise run test-desktop`, `mise run test-ui`, `mise run metrics`, `mise run metrics-desktop` and `git diff --check`. Require zero exit codes and no production limit violations.
- [x] Commit as `Verify and document the Linux Companion workflow`.
- [ ] Open the linked PR, obtain one completed Codex review, inspect all feedback, address valid findings and verify fresh CI on the final head. Follow the repository merge authorization rules.
