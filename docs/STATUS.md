# Project status

## Shared folder progress

[GROV-165](https://torfstack.atlassian.net/browse/GROV-165) and
[issue #224](https://github.com/torfstack/grove/issues/224) show a spinner
beside the selected folder while **Allow uploads** checks access. Home
and Shared with me keep the sign-in announcement and leave other rows
and the header clear. Seven Chromium cases and six WebKitGTK sizes passed with simulated approval
and denial. No live Drive permissions changed.
Codex reviewed `9b0ba44` with no findings.

## Apple Silicon acceptance

[GROV-161](https://torfstack.atlassian.net/browse/GROV-161) and
[issue #223](https://github.com/torfstack/grove/issues/223) add a
[Mac desktop guide](DESKTOP.md#macos-companion-on-apple-silicon) and
[reproducible checks and results](TESTBED.md#apple-silicon-companion-acceptance).
`mise run test-macos-acceptance` passed on macOS 27.2.1 arm64. The run
exposed a collision recovery bug. [Validation cleanup](decisions/0074-validation-probe-aliases.md)
now visits the owned spelling before its failed alias, preserving identity
checks. All six case and Unicode combinations passed on retry.

The [follow-up checks](TESTBED.md#interactive-and-live-results-on-2027-01-02)
passed login, reboot, both menus and real banner routing in a disposable
macOS 15.7.7 guest. The build aligns all three deployment targets with
the plist and ad hoc signs Grove Alerts. Account numbers now precede the
message so they survive truncation. Live Drive tests on the host passed,
including watched uploads and recovery with and without a helper restart.
One subsequent no-op timestamp check failed once. A repeat passed and
both runs had identical file contents. Capture the affected path if it
recurs. VM suspension passed. Physical sleep with a watched edit remains
[open](TESTBED.md#remaining-interactive-checks). Codex reviewed `67613bd`
on [PR #227](https://github.com/torfstack/grove/pull/227) with no findings.

## Account-specific Mac notifications

[GROV-160](https://torfstack.atlassian.net/browse/GROV-160) and
[issue #221](https://github.com/torfstack/grove/issues/221) add
[Grove Alerts](decisions/0073-macos-notifications.md) to the Companion.
On Apple Silicon, simulated Notification Center clicks reopened both
numbered windows through LaunchServices. A concurrent permission denial
initially interrupted a click. The helper now waits for both operations.
Offline tests covered fixed text, duplicate suppression, recurrence,
clearing and a successful download from simulated Drive after denial.

The [real banner check](TESTBED.md#mac-companion-notification-acceptance)
passed in the disposable GROV-161 guest.

## Local edits on macOS

[GROV-159](https://torfstack.atlassian.net/browse/GROV-159) and
[issue #219](https://github.com/torfstack/grove/issues/219) add opt-in
[FSEvents watching](decisions/0072-macos-local-watching.md) to two-way
Companion accounts. On Apple Silicon an external edit triggered an early
scan without moving the 15-minute deadline. A helper staging write stayed
quiet. Tests simulated burst and dropped events, sleep and startup failure.
The verified stopped service allowed disabling watching before restart.
No physical sleep cycle or live Google account was used. Seven browser
checks passed. The tray requires cgo. Portable CLI and daemon builds
passed without it. Native linker warnings remain.

## Two Mac accounts and safe removal

[GROV-158](https://torfstack.atlassian.net/browse/GROV-158) and
[issue #217](https://github.com/torfstack/grove/issues/217) add
[numbered Companion windows and per-account cleanup](decisions/0071-macos-account-removal.md).
Two simulated Drive accounts synced concurrently on Apple Silicon. In a
separate test with two paused launchd helpers, the second kept its session,
credentials and files while the first disconnected, reconnected and reset.
Both windows reopened independently. Recovery tests rejected a changed
service configuration and a new daemon owner, then completed on retry.
Removal tests used fixture credentials. Live Google and Keychain removal
remain untested. Native builds still emit linker warnings.

## macOS Companion menu and login startup

[GROV-157](https://torfstack.atlassian.net/browse/GROV-157) and
[issue #215](https://github.com/torfstack/grove/issues/215) add the
[menu bar and login preference](decisions/0070-macos-companion-menu.md).
On Apple Silicon, the native test hid the window, reopened and focused it
through both a second process and LaunchServices, and quit via the registered
shortcut. Seven template icons produced distinct light and dark AppKit
renders. The disposable helper kept the same session through login changes
and stopped cleanly from both launch paths. Seven Chromium checks passed
including reduced motion. The local linker warned about deployment targets.

Codex review of `7de98f1` on [PR #216](https://github.com/torfstack/grove/pull/216)
found that the menu hid Stop after an interrupted shutdown. The menu now
offers **Finish stopping sync** for a verified stopped job still loaded in
launchd. The disposable test covers termination and unloading separately.

The [two-login check](TESTBED.md#mac-companion-login-acceptance) passed
with startup enabled and disabled in the disposable macOS guest.

## macOS Companion background sync

[GROV-156](https://torfstack.atlassian.net/browse/GROV-156) and
[issue #213](https://github.com/torfstack/grove/issues/213) connect the
[sync build](DEVELOPMENT.md#macos-companion-sync) to the manually loaded
LaunchAgent. Download-only and two-way simulated Drive tests exercised
pause, resume, Sync now, incomplete listings and recovery. A disposable
paused launchd helper retained its session when the desktop connection
reopened. The native windows and seven Chromium checks passed on Apple
Silicon with local deployment-target linker warnings. Live Google sync
and interactive acceptance remain untested. GROV-157 covers menu bar,
window and login preferences.

## macOS Companion sign-in

[GROV-155](https://torfstack.atlassian.net/browse/GROV-155) and
[issue #211](https://github.com/torfstack/grove/issues/211) add
[Google sign-in and folder review](DEVELOPMENT.md#macos-companion-setup).
The native setup screen and separate simulated preview opened on Apple
Silicon. Seven browser fixtures passed. No live OAuth or Drive test was
run. The local linker warned about deployment targets.

## macOS Companion service

[GROV-154](https://torfstack.atlassian.net/browse/GROV-154) and
[issue #208](https://github.com/torfstack/grove/issues/208) add a
[launchd manager](decisions/0069-macos-desktop-agent.md) for prepared
Mac accounts. The disposable native check ran a paused groved, restarted
the loaded job, verified graceful stop and repeated manual loading.
Codex review of a53eca8 on [PR #210](https://github.com/torfstack/grove/pull/210)
found that cancellation after termination could leave a stopped job loaded.
Retrying Stop now verifies the stopped job and resumes unloading it.
No live Drive, actual login or real account was involved.

## macOS Companion preview

[GROV-153](https://torfstack.atlassian.net/browse/GROV-153) and
[issue #206](https://github.com/torfstack/grove/issues/206) add an
[isolated preview](DEVELOPMENT.md#macos-companion-preview) of the shared
Svelte Companion. On Apple Silicon the native navigation check passed
directly and through Launch Services. The preview exposes only simulated
status, account and activity. No live Drive testing or login changes.
Native checks also required a portable daemon progress fixture and a
separate tray click handler.

## Linux Companion

[GROV-150](https://torfstack.atlassian.net/browse/GROV-150) and
[issue #204](https://github.com/torfstack/grove/issues/204) keep the
Home and Settings header aligned. Shared spacing, a divider inside the
header and reserved scrollbar space keep the brand in place. Seven
Chromium cases passed, including large text, two accounts, save feedback
and reduced motion. WebKitGTK passed at all six sizes under Xvfb.
Codex reviewed `2a9128c` with no findings. A further large-text check
led to stacking the account label below Grove when space is tight.

[GROV-151](https://torfstack.atlassian.net/browse/GROV-151) and
[issue #203](https://github.com/torfstack/grove/issues/203) add the
[Shared with me browser](decisions/0068-shared-browser.md). Choose
**Home → Shared with me → Browse**. Direct selections use a registered
sibling folder. Existing shortcuts keep their local paths. Simulated
Drive tests cover paging, nested selection, preview, permission and scope
changes, retained copies, duplicate targets, isolated file edits, lost
responses, ignore rules, duplicate display paths and reset. The Codex
review of 0521811 on [PR #205](https://github.com/torfstack/grove/pull/205)
identified one durability gap. Grove now syncs the parent directory before
saving the sibling identity. The desktop fixture covers navigation, search,
online open and explicit download approval. Live Drive behavior remains
unverified.

[Issue #199](https://github.com/torfstack/grove/issues/199) adds
[shared folders on Home](decisions/0067-shared-access.md) and Linux file
manager actions. The desktop recognizes shortcuts automatically. Keep offline
downloads one copy per target. Uploads require separate approval even on
two-way accounts. Simulated Drive tests cover duplicate paths, scope and
permission checks, nested additions, simultaneous edits, retained revisions,
review, lost write responses and local-only deletion. The browser fixture
covers online access, download and upload approval, and conflict review.
Codex reviewed `148e0f0` and found that local additions could exceed the
remote scanner’s item or nesting limits. The planner now checks the entire
batch before sending changes. Regression tests cover the last permitted
item and folder level, overflow, and an untouched edit in a blocked batch.
Chromium, WebKitGTK and the isolated Debian Nautilus and Dolphin package
checks passed. Testing used simulated Drive responses only.

[Issue #197](https://github.com/torfstack/grove/issues/197) adds
[shared folder shortcuts](decisions/0066-shared-folder-shortcuts.md).
Use **Settings → My Drive → Review folder shortcuts → Keep offline**.
Offline tests cover read-only updates in both modes, lost access, retained
edits, interrupted transfers, collisions and duplicate targets. Codex review
of `5bf9e87` identified two recovery gaps. Tests now exercise interrupted
folder publication and a published file disappearing from Drive before
the completion record is saved. Recovery can run without target access.
All seven Chromium cases and the WebKitGTK 6 fixture passed. Testing used
simulated Drive responses only.

[Issue #195](https://github.com/torfstack/grove/issues/195) lets desktop
download-only setup and sync [skip unsupported files](decisions/0065-skipped-downloads.md).
Use **Retry setup** on a saved draft. Home lists the affected paths and reasons.
Offline tests reproduced the original preparation error with a Drive shortcut
and covered retry, retained copies, selection changes and strict two-way checks.
All seven Chromium cases and the WebKitGTK 6 fixture passed. The affected
account was not accessed.

[Issue #193](https://github.com/torfstack/grove/issues/193) adds
[byte progress](decisions/0022-transfer-progress.md) to Landscape Home.
Each direction shows file counts, transferred bytes and recent speed while
active. Offline tests cover concurrent reads, a partial upload, a failed
advisory write and ownership loss. The desktop fixture passed all seven
Chromium cases. Live Drive transfers were not exercised.

[Issue #191](https://github.com/torfstack/grove/issues/191) keeps the inline
Account spinner visible while retrying a busy credential lock for up to two
seconds. The lookup stops on cancellation or a changed connection. Disconnect
and reset still require exclusive access without waiting for a retry.

[Issue #189](https://github.com/torfstack/grove/issues/189) brings
[Landscape](spec/000059-landscape-design.md) to Home and Settings.
The illustration follows observed sync activity. The Account transition
waits for verification and preserves the inline spinner. Reduced motion
keeps feedback static. The Saved fade includes the work from
[PR #184](https://github.com/torfstack/grove/pull/184). The synthetic
fixture passed all seven Chromium cases and a WebKitGTK 6 run.

[Issue #187](https://github.com/torfstack/grove/issues/187) extends the
Schedule fix to every preference save. Settings blocks interaction as a
whole, keeping native control styles and existing disabled states intact.
Browser tests cover Bandwidth, Activity and Schedule.

[Issue #185](https://github.com/torfstack/grove/issues/185) keeps the
Schedule and startup controls visually stable during saves. The panel
temporarily blocks interaction without changing native control styles.
Browser tests cover both checkboxes and focus recovery after a failed save.

[Issue #181](https://github.com/torfstack/grove/issues/181) lets Home
expand to the same 800 px content limit as Settings. The banner, header
and bottom controls extend through the 20 px side padding. Browser tests
cover the compact layout, an 829 px window and a wider centered layout.

[Issue #179](https://github.com/torfstack/grove/issues/179) shows account
checks inline and routine loading beside Grove. Slower preference saves
show a spinner and **Saving…** after 300 ms. Successful saves briefly show
**✓ Saved**. The browser fixture checks layout, reduced motion, completion
and failure feedback.

[Issue #177](https://github.com/torfstack/grove/issues/177) moves the
[Companion frontend](decisions/0064-companion-frontend.md) to Svelte 5,
strict TypeScript and Vite. Bun runs the frontend build and checks.
The clean build without Node or npm reproduced the embedded bundle.
All five browser cases passed, including selected-folder setup, and both
README screenshots matched byte for byte.

[Issue #175](https://github.com/torfstack/grove/issues/175) shows **Watch for
local file changes** and **Start at login** as checkboxes in Schedule and
startup. Each saves independently and shows the verified value after a
failed change. File watching remains limited to two-way sync.

[Issue #173](https://github.com/torfstack/grove/issues/173) keeps Settings
in place while saving. A live region announces pending saves immediately.
The header displays **Saving…** after 300 ms. Sign-in guidance and errors
retain their full messages.

[Issue #171](https://github.com/torfstack/grove/issues/171) disables WebKit's
smooth scrolling in the GTK window and reuses unchanged Activity rows during
polls. Native input handling and Wails' GPU settings stay in place. In an
isolated Xvfb comparison using Grove's Wails window, synthetic rows and
WebKitGTK 2.54.6, three bursts of ten wheel ticks each moved 670 px per
burst. The final scroll event followed the last wheel event by 206–208 ms
before the change and 0 ms after it (rounded to milliseconds). This measures
event timing under X11. Physical display latency on Wayland remains unmeasured.

[Issue #167](https://github.com/torfstack/grove/issues/167) adds
[Reset Grove](DESKTOP.md#reset-grove) under **Settings → Account**.
The [reset procedure](decisions/0063-desktop-reset.md) releases only
the current connection’s folder reservation and preserves local and
Drive files. Ordinary disconnect keeps the reservation and history.
Browser checks cover cancellation, interruption and first-run defaults.
Tests with an isolated keyring and a packaged Debian guest verified
credential cleanup and retained files using synthetic data.

[Issue #165](https://github.com/torfstack/grove/issues/165) adds a
**System / Light / Dark** theme switch at the top of Settings. It applies
immediately and stays available when sync is stopped. An isolated Linux
session with a simulated dark desktop verified keyboard selection and
restoring a saved Light override after relaunch.

[Issue #163](https://github.com/torfstack/grove/issues/163) implements
[Phase 1](implementation-plans/000058-companion-plan.md) of the
[Companion design](spec/000058-companion-design.md). The compact window
shows verified status, the local folder and three recent changes.
Settings groups account, sync and diagnostic controls. Review folder and
direction changes separately. The [README](../README.md) shows the refreshed
sign-in and Companion screens. Shared downloads and storage limits remain
future work.

Chromium passed all five viewport and theme cases. In isolated Xvfb sessions,
the native build displayed first run and reused the account window. With
synthetic status, activity and tray observations, keyboard navigation,
separate account windows, tray reopening and live dark/light changes passed.
The packaged Debian guest passed selection, upload, conflict resolution and
restart checks using simulated Drive data. No live Google account was used.

Formatting, both lints, offline tests, race tests, desktop tests and both
metrics checks passed. A Git marker above temporary profiles reproduced
the initial tray and desktop failures. Use a private `TMPDIR` outside
Git when the sandbox mounts `/tmp/.git`.

## Automatic restart after development builds

[Issue #161](https://github.com/torfstack/grove/issues/161) adds [automatic daemon replacement](decisions/0061-development-daemon-restart.md) for native Linux development builds. A disposable systemd test verifies a new daemon session and continued sync with the same schedule. Offline tests cover contention across both accounts, paused settings, stopped and unrelated services, and restart failures.

## Desktop activity filters

[Issue #169](https://github.com/torfstack/grove/issues/169) extends [#159](https://github.com/torfstack/grove/issues/159) to hide metadata-only skips alongside unchanged files before selecting recent changes or counting activity. **Settings → Activity and exclusions → Show routine file checks** restores both for the account. Both lists highlight conflict skips with a label and a subtle red background. History retention and sync behavior stay the same.

## Desktop local file watching

[GROV-149](https://torfstack.atlassian.net/browse/GROV-149) and [issue #157](https://github.com/torfstack/grove/issues/157) add [optional local watching](decisions/0060-desktop-watching.md) for Linux desktop two-way accounts. A process test enables watching on a running daemon and observes a new local folder reach a simulated Drive before the five-minute scan. No live Drive test was run.

## Pre-release profile cleanup

[Issue #155](https://github.com/torfstack/grove/issues/155) removes version-1 sync recovery and migration. Grove rejects unsupported records before recovery. Current profiles still transition from version 2 to version 3 for two-way sync. See [decision 59](decisions/0059-retire-v1-state.md).

## Two-pine icons

[GROV-145](https://torfstack.atlassian.net/browse/GROV-145) adds the two-pine launcher, desktop header and [seven tray states](decisions/0058-transfer-icons.md).
The [README](../README.md) pairs the launcher icon with a text heading so the project name follows GitHub’s page colors.
An isolated Waybar session displayed all seven embedded icons on light and dark panels.
GNOME and KDE Wayland guests verified the launcher ID and window reuse.
Plasma registered the tray and both guests kept sync running after the window closed.
Chromium verified active arrows, return to the paired pines, dark mode and reduced motion.
Linux tests checked the macOS template masks. Native macOS menu bar appearance remains unverified.

## Linux onboarding and package verification

[GROV-139](https://torfstack.atlassian.net/browse/GROV-139) adds a [configured package rehearsal](../contrib/linux/README.md#rehearse-a-configured-upgrade), sign-in and recovery guidance, and [reproducible screenshots](DEVELOPMENT.md#refresh-the-readme-screenshots). Debian, Ubuntu, Fedora and Arch installed and upgraded with the same synthetic client. [PR #144](https://github.com/torfstack/grove/pull/144) review of `2a0a3b7` found Docker rejected relative output paths. The builder now resolves the path before mounting it and the rehearsal uses a relative output directory. Chromium checked both sign-in modes at 420 and 760 pixels. The [signed update rehearsal](../contrib/linux/README.md#rehearse-signed-updates) verified four synthetic packages and rejected tampering, missing targets and a wrong version.

The hosted workflow still produces unsigned drafts with a file picker. An approved publisher client, distribution license, trusted signing identity and live first sync and refresh on upgrade remain open. See [release prerequisites](decisions/0043-release-readiness.md#owner-decisions-before-distribution).

## Getting started

[GROV-138](https://torfstack.atlassian.net/browse/GROV-138) moves detailed instructions from the [README](../README.md) into guides for the [Linux desktop](DESKTOP.md), [command line](CLI.md) and [development](DEVELOPMENT.md).

## Native credentials

[GROV-132](https://torfstack.atlassian.net/browse/GROV-132) adds [native OAuth storage](decisions/0057-native-credentials.md). Isolated GNOME Keyring tests covered locked login, unlock and daemon restarts. Debian 13 KWallet 6 under Xvfb passed synthetic sign-in, refresh, cross-process reopening and scoped deletion with an explicit interactive collection unlock. These tests use synthetic Drive responses. The [macOS CI job](https://github.com/torfstack/grove/actions/runs/52731401758/job/163201718899) passed native Keychain sign-in, refresh across processes and scoped deletion. [PR #140](https://github.com/torfstack/grove/pull/140) received a clean Codex review on 346cb82.

## Development cleanup

[Issue 137](https://github.com/torfstack/grove/issues/137) adds [`mise run clean`](CODING.md#local-and-ci-checks) for the shared Go build cache and unused Grove Docker images. Preview with `mise run clean -- --dry-run`.

## Architecture audit

[GROV-107](https://torfstack.atlassian.net/browse/GROV-107) found [a conflict rollback defect](SYNC-ARCHITECTURE-AUDIT.md) in a temporary test. After a rejected save, two in-memory entries can reference the same conflict. No on-disk corruption was demonstrated. [GROV-131](https://torfstack.atlassian.net/browse/GROV-131) tracks the rollback fix.

[GROV-111](https://github.com/torfstack/grove/issues/127) adds rejected and ambiguous save tests for downloads, conflicts and upload cleanup. A cloud resolution could leave a profile unable to reopen between saves. It now commits the baseline and conflict removal together. Offline tests also cover cancellation during Drive backoff and failed desktop disconnects after a service ownership change.

[GROV-115](https://github.com/torfstack/grove/issues/129) fixes GROV-131 and normalizes conflict candidates without mutating earlier snapshots. Named downloads and conflict capture follow the [state commit contract](decisions/0054-state-commit.md). The 101-file benchmark retained 113 state replacements and 446 fsync calls.

[GROV-119](https://github.com/torfstack/grove/issues/131) separates [transfer responsibilities](decisions/0055-transfer-boundaries.md) and limits upload replay to reads and revision management. Both Linux builds have 44 executor methods and no forbidden dependencies.

[GROV-124](https://github.com/torfstack/grove/issues/133) consolidates [three of four short duplicate pairs](decisions/0053-maintainability-limits.md#short-duplicate-review). Tray shutdown stays independent. The blocking threshold remains 150 tokens.

[GROV-127](https://github.com/torfstack/grove/issues/135) enforces [transitive engine import boundaries](decisions/0056-architecture-checks.md) in both builds. Structural rankings remain advisory. The isolated path probes cover permitted and prohibited dependencies with both tag selections. Against 559b4b9, the offline comparison measured 83.0% overall (+0.2 percentage points), 83.7% in the engine (+0.3) and 65.7% for the separate desktop profile (+0.2). Recovery and service failure paths remain priorities for the advisory goals.

## Maintainability cleanup

[GROV-56](https://torfstack.atlassian.net/browse/GROV-56) tracks 65 production functions at `b63983d`. [GROV-58](https://github.com/torfstack/grove/issues/103) separates CLI conflict commands and recovery dispatch. Maximum cognitive scores in the two groups fell from 54 and 29 to 21 and 11. CLI coverage rose from 85.3% to 87.5%. The new tests caught inverted deletion labels and lost pending reports in an isolated copy.

[Fixture cleanup](https://github.com/torfstack/grove/issues/105) brings six more functions within the limits. Fixture coverage rose from 82.0% to 85.4%. Tests exercise changed ownership, foreign descendants on later pages and retry after uncertain writes.

[Desktop and tray cleanup](https://github.com/torfstack/grove/issues/106) brings 12 more functions within the limits. Race tests exercise shutdown and service ownership changes. A cancellation during D-Bus publication now exits cleanly while ordinary publication and cleanup failures remain visible. Linux desktop and UI checks, offline launchd fixtures and portable Darwin CLI and daemon builds passed. The native macOS tray needs a Mac for verification.

[State validation](https://github.com/torfstack/grove/issues/108) brings seven more functions within the limits. Tests reject changed trash revisions, missing upload pins, incorrect checkpoint counts and overlapping moves. Invalid checkpoint history prevents Drive access.

[Scanning and planning](https://github.com/torfstack/grove/issues/110) brings nine more functions within the limits. Nested incomplete listings produce no snapshot. Deletion resolution checks local reappearance and rejects changes to the reviewed revision.

[Conflict handling](https://github.com/torfstack/grove/issues/111) brings five more functions within the limits. Tests verify that a replaced cloud stage cannot overwrite local edits and that revision metadata changes invalidate captured evidence.

[Execution](https://github.com/torfstack/grove/issues/112) brings five more functions within the limits. Tests check that intent is durable before publication and that a mismatched remote identity cannot clear trash recovery.

[Recovery and orchestration](https://github.com/torfstack/grove/issues/113) brings 12 more functions within the limits. Move recovery now keeps the journal and prior baseline if the destination disappears before the final check. Tests also cover lock release after a failed profile commit.

[Daemon scheduling](https://github.com/torfstack/grove/issues/115) brings four more functions within the limits. Tests exercise startup, timer and watcher behavior with cancellation and job cleanup.

[OAuth and Drive request handling](https://github.com/torfstack/grove/issues/117) brings the last two functions within the limits. Tests check that invalid callbacks leave sign-in pending and Drive closes rejected responses before retrying reads.

[The final audit](decisions/0053-maintainability-limits.md) accounts for all 65 functions. Both builds fell from 156 production findings to zero. [Issue 118](https://github.com/torfstack/grove/issues/118) replaces the production comparison with direct checks. Test diagnostics and coverage remain advisory. [GROV-146](https://torfstack.atlassian.net/browse/GROV-146) verifies restart after failed journal saves for creates and updates. Offline retries preserve later local edits and commit the staged revision without repeating remote writes. Desktop service failure tests follow.

## Coding guidelines and enforcement

[Issue 99](https://github.com/torfstack/grove/issues/99) covers the [contributor guide](CODING.md), [lint audit](decisions/0051-coding-checks.md) and CI checks for default and Linux desktop builds. Run `mise run lint` and, with native Linux dependencies, `mise run lint-desktop`. [Issue 101](https://github.com/torfstack/grove/issues/101) adds [coverage and maintainability reports](CODING.md#coverage-and-maintainability), targeted Go checks and ESLint. The first refactors simplify fixture dispatch, daemon configuration and conflict restoration. The [original baseline](decisions/0052-maintainability.md) explains the initial thresholds.

## Initial Drive latency

[Issue 97](https://github.com/torfstack/grove/issues/97) combines [adjacent anonymous download saves](decisions/0050-combined-journal.md) while retaining a verified recovery record for every publication. On the [101-file workload](TESTBED.md#combined-initial-journal-saves) disk-backed median time fell from 3.968 to 2.756 s and sync calls from 646 to 446. Live default runs took 6.357–7.269 s with overlapping control timings. One 32-file run reached 4.710 s. The five-second goal remains unmet at the 16-file default.

[Issue 95](https://github.com/torfstack/grove/issues/95) uses [anonymous staging](decisions/0049-anonymous-download.md) for eligible small initial downloads on Linux. On the [101-file workload](TESTBED.md#anonymous-staging-on-linux), sync calls fell from 1,151 to 646 and disk-backed offline median time fell from 7.047 to 3.968 s. Live runs with the default 16-file window took 6.488–7.200 s versus 8.448–8.783 s with named staging. Verified state and completion remain durable per file. Unsupported systems retain named staging.

[Issue 93](https://github.com/torfstack/grove/issues/93) isolated [queue waits and local storage cost](TESTBED.md#ordered-queue-and-storage-timing). Across eight 101-file live runs the execution loop spent 6.819–6.921 s outside writer waits for media and verification. Keep the existing scheduler. With no network delay, `mise run bench-initial-storage` took a median 7.047 s on the live test filesystem versus 14.27 ms on tmpfs. Profile state files and directory syncs alone took 5.071 s in a separate trace. Investigate durable profile updates before further concurrency tuning. The five-second live target remains unmet.

[Issue 91](https://github.com/torfstack/grove/issues/91) tested [grouped metadata checks](TESTBED.md#grouping-metadata-checks) on a disposable 101-file tree. Grouping reduced HTTP requests from 205 to 157–169 at equal Drive call counts. Timings of 8.660–9.015 s showed no clear speedup. Individual requests remain the default. One ungrouped trial had 49 repeat checks and took 13.039 s. The other took 8.413 s without repeats.

[Issue 89](https://github.com/torfstack/grove/issues/89) delays [metadata verification](decisions/0048-drive-latency.md) behind earlier media transfers. In a [live comparison](TESTBED.md#drive-verification-after-stalls) with a two-second stall, repeat checks fell from 11 to zero. Ordinary revised 16-file runs took 8.631–8.864 s. Five seconds remains unmet. The test now separates HTTP retries from repeat checks. The prior 21 extra attempts remain unattributed.

## Initial sync checkpoints

[Issue 87](https://github.com/torfstack/grove/issues/87) adds [durable history](decisions/0047-initial-checkpoints.md) for append-only initial sync. The [offline 10,000-file benchmark](TESTBED.md#initial-read-scaling) fell from 101.116 s to a median 1.306 s across five runs. At 1,000 files the median was 0.146 s. Linux crash, corruption, resume, foreign probe preservation and reader checks passed. Successful population restores a self-contained state file. Keep the whole profile together during recovery. The live 101-file sample took 11.614 s versus 8.858 s previously, with 21 additional metadata requests. No live speedup was observed.

## Linux beta acceptance on 2026-12-29

[Issue 83](https://github.com/torfstack/grove/issues/83) covers the package and live checks below. [GROV-41](https://torfstack.atlassian.net/browse/GROV-41) remains blocked. Only one dedicated test grant is available. Offline independent-account and second-account disconnect tests passed. Once a second grant is available, follow [the isolation procedure](spec/000047-live-accounts-design.md) for concurrent transfers, pause, restart, disconnect and cleanup.

## File manager integration

Ubuntu 24.04, Fedora 45 and Arch x86-64 containers built and installed the desktop and three matching [add-ons](../contrib/filemanagers/README.md), instantiated the Nautilus provider and loaded both Dolphin modules. Removing the add-ons left the desktop installed. Debian 13 graphical checks passed again. GROV-143 subsequently verified online and offline emblems and account-specific status actions in Nautilus and Dolphin under Xvfb on all four distributions. These sessions used synthetic profiles and a stand-in to capture desktop activation arguments.

[GROV-44](https://torfstack.atlassian.net/browse/GROV-44) checks the shared registry before returning badges or accepting file manager actions. A Linux inode change after the last successful sync marks an item pending even when an edit preserves size and modification time. Metadata-only changes can also appear pending until the next sync.

[GROV-34](https://torfstack.atlassian.net/browse/GROV-34) adds optional [Debian packages](../contrib/filemanagers/README.md). In [disposable Xvfb sessions](TESTBED.md#file-manager-packages), Nautilus 48.3 and Dolphin 25.04.3 rendered all five states and passed the account 2 status arguments to a test receiver. Uninstall preserved the synced fixture. The service and account records were synthetic. Live Drive and real systemd sync activation through the file managers remain unverified.

## Google documents

[GROV-35](https://torfstack.atlassian.net/browse/GROV-35) adds [browser links and optional PDF or Office copies](CLI.md#google-docs-sheets-and-slides). Offline HTTP and filesystem tests cover unavailable and changing exports, local edits, exclusions, renames, collisions and parent deletion. Headless Chromium requested the intended Docs, Sheets and Slides URLs with requests intercepted before network access. Codex review of 5da16d3 found that nested folders named `Grove Documents` blocked parent moves. The reservation now applies only to the destination root. Empty and populated nested move tests pass. The [dedicated-account test](TESTBED.md#live-google-documents) verified three editor links, PDF and Office exports and preservation of an edited local copy after a metadata version change. Drive changed a new document during export. Grove refused publication and the next scan succeeded. Fresh Chromium profiles reached Google Accounts for all three links. Authenticated editor interaction remains unverified. Fixture cleanup passed.

## Initial download verification

[Issue 85](https://github.com/torfstack/grove/issues/85) overlaps [post-transfer metadata reads](decisions/0046-verified-reads.md) while retaining ordered publication, one writer and a 4 MiB payload cap. With eight files and simulated 100 ms media and metadata calls, a four-file window took 400 ms versus 900 ms with serial verification. [Local scaling tests](TESTBED.md#initial-read-scaling) identified repeated profile serialization as the next bottleneck on large trees, addressed by issue 87.

The [live comparison](TESTBED.md#comparing-initial-read-windows) took 8.858 s with the selected 16-file window versus 34.186 s on the previous engine in a separate run. A 32-file window took 8.796 s. Both made 205 requests and passed local verification. The five-second target remains open.

## Earlier initial download concurrency results

[GROV-36](https://torfstack.atlassian.net/browse/GROV-36) overlaps [small media reads](decisions/0040-initial-media.md). Eight simulated 100 ms responses took 200 ms versus 800 ms serially, with eight media calls in both cases. This isolates media latency. The [dedicated-account run](TESTBED.md#after-concurrent-initial-media-reads-on-2026-12-29) took 34.186 s for 101 files, 2.265 s for one replacement and a median 865 ms idle. Request counts matched the earlier run and cleanup passed.

## Test shortcuts

[GROV-32](https://torfstack.atlassian.net/browse/GROV-32) adds seven
[opt-in mise tasks](TESTBED.md#test-commands). Desktop Go tests, Chromium
at 420 and 760 pixels, a disposable systemd unit, sustained sync and
daemon recovery, and both console logins passed. Package checks use
temporary output and the committed source. Live performance gate and
argument checks used a stand-in for Go. No Drive requests were made.

## Linux storage recovery

[GROV-37](https://torfstack.atlassian.net/browse/GROV-37) adds [storage recovery tests](TESTBED.md#linux-storage-and-crash-recovery). A partial download retried successfully after simulated ENOSPC. Corrupt state blocked provider access. Child exits before and after publication recovered without overwriting a same-size edit.

## Native Wayland desktop sessions

[GROV-40](https://torfstack.atlassian.net/browse/GROV-40) adds [GNOME and KDE checks](TESTBED.md#native-wayland-sessions) in disposable Debian guests. GNOME Shell uses window fallback without extensions. Plasma uses the kded6 watcher. The tests check the Wayland protocol, tray availability, desktop notification receipt and sync after desktop exit. Physical rendering and pointer input remain manual.

## Graphical login and reboot

[GROV-31](https://torfstack.atlassian.net/browse/GROV-31) adds
[`mise run test-login-reboot`](TESTBED.md#graphical-login-and-reboot).
Debian 13 started the enabled user daemon and optional tray on both
graphical logins. The same daemon kept syncing after desktop exit.
A changed kernel boot ID and verified file revisions confirmed reboot
and recovery. The guest uses a virtual X11 screen, a simulated tray
host and synthetic Drive data. Physical machines and Wayland remain
unverified.

## Offline sync benchmarks

[GROV-30](https://torfstack.atlassian.net/browse/GROV-30) adds
[`mise run bench`](TESTBED.md#offline-sync-benchmarks). Across five
memory-backed samples with 1,000 files, a one-file update took a median
26.72 ms on a flat tree and 44.71 ms across 110 directories. Idle sync
transferred nothing. Repeated initial downloads, lint, offline tests and
race tests passed. Routine CI does not run the benchmarks.

## Workflow integration tests

[GROV-29](https://torfstack.atlassian.net/browse/GROV-29) adds
[`mise run test-ci`](decisions/0039-workflow-tests.md). Seven Git tests
and five act tests passed locally. Reversing the Linux job condition in
a temporary copy caused the code-only PR test to fail as expected.
CI runs the suite for workflow and tooling changes. GitHub dispatch and
real release creation remain outside the local tests.

## Markdown-only CI

[GROV-28](https://torfstack.atlassian.net/browse/GROV-28) uses a
[shared Git comparison](decisions/0038-markdown-ci.md) to skip code
checks and packaging for Markdown-only PRs and main pushes. Local tests
cover mixed changes, later commits, renames, deletions, large diffs and
unavailable history. Local act runs skipped expensive jobs for Markdown
PRs and main pushes and detected a later code commit. Scheduled scans and release triggers are unchanged.

## Packaged two-way acceptance

[GROV-38](https://torfstack.atlassian.net/browse/GROV-38) passed [two-way UI acceptance](TESTBED.md#packaged-two-way-desktop). The initial fake server omitted newly uploaded objects from listings. Returning their metadata and bytes enabled conflict and restart checks to complete. The test uses an instrumented package and synthetic credentials.

## Packaged Linux desktop acceptance

[GROV-27](https://torfstack.atlassian.net/browse/GROV-27) passed the
[download-only desktop workflow](TESTBED.md#packaged-linux-desktop-acceptance-on-2026-12-28)
using an extracted Arch package, browser consent and a real user service.
The desktop verified a fresh setup, manual sync and status after restart.
All six files matched after remote changes. A temporary Git marker above
the test profile caused the daemon to exit. Restart succeeded once the
marker disappeared. Cleanup removed the test unit and trashed all 11
fixture objects. GROV-31 later exercised graphical login and reboot in a VM.

## Live Drive performance

[GROV-26](https://torfstack.atlassian.net/browse/GROV-26) adds a separately
gated [live comparison workload](TESTBED.md#live-drive-performance).
On a dedicated account, the current engine downloaded 101 files in
102.054 seconds, updated one file in 2.171 seconds and took a median
930 ms for idle sync. All local hashes matched. Each idle run made
three requests and downloaded no files. Both engines used the same
request counts. Fixture cleanup completed. More samples are needed to estimate a timing improvement.

## Large-tree performance

[GROV-25](https://torfstack.atlassian.net/browse/GROV-25) reduces repeated
[destination validation](decisions/0037-destination-validation.md) and
profile serialization. [Measurements](TESTBED.md#large-tree-performance)
cover the 1,000-file fixture and the previously timed-out variants.
One-file updates took 24–28 ms on a memory-backed filesystem. The opt-in
race workload passed in 145 seconds and the disk run in 255 seconds. The ordinary offline and race suites
and lint passed.

## Sustained sync and login recovery

[GROV-24](https://torfstack.atlassian.net/browse/GROV-24) passed [offline acceptance](TESTBED.md#sustained-linux-sync)
for two 1,000-file profiles. Both completed 37 cycles with repeated
outages and interrupted downloads. Six two-way edits uploaded once each.
The conflict retained both versions. Separate checks passed for daemon
restart, writer exclusion and two isolated Linux logins. These checks use
synthetic Drive data. See GROV-31 for graphical login coverage.

## Simultaneous Google accounts

[GROV-41](https://torfstack.atlassian.net/browse/GROV-41) is blocked pending explicit live enablement and two dedicated grants. The independent account and disconnect tests passed with race detection. Follow the [live acceptance procedure](spec/000047-live-accounts-design.md) once enabled.

[GROV-22](https://torfstack.atlassian.net/browse/GROV-22) adds [two independent windows](spec/000035-multiple-accounts-design.md)
with separate tray controls and user services. Offline fixtures exercise
concurrent downloads, startup interruption, restart, overlap rejection,
failed sign-in and disconnect targeting. Xvfb showed two numbered windows
and reused account 2 on duplicate launch. Codex reviewed 6d0a75f and found
that opening another window could share a transient service lifetime.
The launcher now requests an independent user service. Two live Google
accounts remain unverified.

## Desktop account recovery

[GROV-39](https://torfstack.atlassian.net/browse/GROV-39) adds [in-place reauthorization](spec/000045-account-recovery-design.md) for newly configured accounts. Isolated OAuth checks cover both directions, canceled and denied access, different identities and insufficient scope. The browser fixture checks the action at both widths. No live credentials were used.

## Desktop sync diagnostics

[GROV-21](https://torfstack.atlassian.net/browse/GROV-21) adds [failure guidance](spec/000034-sync-diagnostics-design.md) for the latest desktop attempt. Account checks, scheduled retries, interrupted downloads and conflict review use existing safeguards. Offline tests cover redaction and single-attempt upload failures. Browser fixtures exercise recovery and clearing stale guidance. Live Drive failures and in-place reauthorization are outside these checks.

## Google sign-in for configured desktops

[GROV-20](https://torfstack.atlassian.net/browse/GROV-20) adds [direct browser sign-in](spec/000033-desktop-google-sign-in-design.md) to configured packages. Unconfigured builds retain the file picker. [Dedicated account and packaging checks](TESTBED.md#configured-desktop-sign-in) passed, including cancellation with a prior grant, retry and both access levels. No production identity is provided. A publisher-owned project, consent configuration and restricted-scope verification remain [public release prerequisites](decisions/0033-desktop-google-sign-in.md).

## Linux desktop navigation

[GROV-19](https://torfstack.atlassian.net/browse/GROV-19) adds [persistent navigation and a sync dashboard](spec/000032-desktop-navigation-design.md). The display uses existing service ownership and attempt records. [Desktop checks](TESTBED.md#desktop-navigation) cover navigation, transfer counts, confirmation and unavailable services. The built window was checked with isolated XDG paths and simulated status. Live account changes and real network failure were outside the UI checks.

## Linux release readiness

[GROV-43](https://torfstack.atlassian.net/browse/GROV-43) adds [release gates](decisions/0043-release-readiness.md), dependency notices and numeric version validation. Installation and upgrade checks passed for all four targets. Each now checks the installed `grove-desktop --version` against the requested diagnostics version. Disposable signature checks rejected changed data and a changed manifest. Publisher licensing, signing and OAuth approval remain open.

## Linux release builds

[GROV-23](https://torfstack.atlassian.net/browse/GROV-23) adds [versioned packages](spec/000036-linux-release-design.md).
Local Docker dry runs installed 0.0.0, upgraded to 0.0.2 and verified
layouts and SHA-256 checksums for all four distributions. Tagged pushes
stage unsigned drafts. The release-writing step remains untested.

## Local Linux packages

[GROV-3](https://torfstack.atlassian.net/browse/GROV-3) adds [local builds](../contrib/linux/README.md) for Debian, Ubuntu, Fedora and Arch. [Decision 32](decisions/0032-linux-install.md) keeps the four commands in one package and preserves user-owned activation and data. [Lifecycle checks](TESTBED.md#native-linux-packages) passed on all four systems. The packages are unsigned. Public distribution, source setup migration and testing a real login cycle remain outside this work.

## Linux live acceptance

[GROV-17](https://torfstack.atlassian.net/browse/GROV-17) passed on `11ff50b` with the dedicated Drive account. The [acceptance record](TESTBED.md#live-linux-sync-acceptance-on-2026-12-28) covers selected two-way sync, ignore rules and re-inclusion, bandwidth limits, cancellation and retry, daemon sync, conflict notification and resolution, and fresh setup after disconnect. All remote fixtures went to Trash and the temporary local runs were removed. The isolated window check covered the initial connection screen only.

## Private diagnostics

[GROV-42](https://torfstack.atlassian.net/browse/GROV-42) adds [local JSON reports](spec/000048-diagnostic-export-design.md) from the status page. Tests cover private permissions, fresh names, rejected directory redirects, unknown values and both UI widths.

## Desktop bandwidth limits

[GROV-14](https://torfstack.atlassian.net/browse/GROV-14) adds [independent upload and download limits](spec/000030-bandwidth-design.md). [Decision 31](decisions/0031-bandwidth.md) covers aggregate pacing and live settings changes. Controlled-clock tests cover shared rates, unlimited mode, cancellation, retry and interrupted download recovery. Local lint, desktop build, mock settings and focused Drive race checks passed. The sandbox blocks loopback and treats temporary profiles as inside Git, so full regular and race verification relies on Linux CI. GROV-17 verified live media pacing and retry. Graphical settings remain untested.

## Google account switching

[GROV-13](https://torfstack.atlassian.net/browse/GROV-13) adds [confirmed disconnect and fresh setup](spec/000029-account-switch-design.md). [Decision 30](decisions/0030-account-switch.md) describes profile isolation and retryable credential cleanup. Offline tests cover account review, cancellation, service ownership, recovery guards, failed consent, interrupted cleanup and separate profile and token paths. A mock bridge exercised confirmation and reset. GROV-17 exercised a single Google account with copied credentials and a simulated service manager. Switching between two accounts through the UI and live systemd remains untested.

## Profile ignore patterns

[GROV-15](https://torfstack.atlassian.net/browse/GROV-15) adds [ignore patterns](spec/000028-ignore-patterns-design.md) to desktop settings and both sync directions. [Decision 29](decisions/0029-ignore-patterns.md) covers preview, retained data and deletion safeguards. Offline tests cover selected and whole-root transfers, stale previews, invalid patterns, retained edits, file and directory collisions, and re-inclusion. A mock bridge exercised preview and save. The Codex review of `391194a` identified a collision check running outside the selection. A regression test reproduces it and verifies that unselected paths are skipped first. GROV-17 verified live exclusion and re-inclusion. Graphical rule editing remains untested.

## Two-way sync for selected folders

[GROV-6](https://torfstack.atlassian.net/browse/GROV-6) enables [selected-folder uploads](spec/000027-selected-writes-design.md) in the shared engine, desktop setup and settings. [Decision 28](decisions/0028-selected-writes.md) covers deletion review and re-selection. Offline tests exercise transfers, conflicts, interrupted recovery, retained siblings, incomplete listings, moved parents and profile locking. GROV-17 verified live selected transfers. Graphical two-way selection remains untested.

## Linux sync notifications

[GROV-16](https://torfstack.atlassian.net/browse/GROV-16) adds [problem notifications](spec/000026-linux-notifications-design.md) for desktop-managed sync. [Decision 27](decisions/0027-linux-notifications.md) covers delivery and session lifetime. A private D-Bus fixture verifies actions, alert grouping and unavailable services. OAuth rejection uses a local test endpoint. GROV-17 delivered a live Drive conflict alert to a private D-Bus service. The desktop notification panel remains untested.

## Recent file activity

[GROV-12](https://torfstack.atlassian.net/browse/GROV-12) adds [filterable activity](spec/000025-desktop-activity-design.md) for desktop-managed profiles. [Decision 26](decisions/0026-desktop-activity.md) describes the private history and retention limits. Update both desktop and daemon to collect future activity. Fake provider checks cover transfer and recovery results. The window was exercised with a mock bridge. Live Drive and graphical desktop checks remain outstanding.

## Desktop conflict review

[GROV-5](https://torfstack.atlassian.net/browse/GROV-5) adds [conflict review](spec/000024-desktop-conflicts-design.md), explicit confirmation and download recovery after interrupted restoration. The desktop uses the [shared settings lease](decisions/0025-desktop-conflict-resolution.md). Fake Drive tests cover stale and canceled choices and interrupted restoration. The window flow was checked with a mock bridge. GROV-17 verified cloud resolution through the engine. Visual conflict resolution remains untested.

## Linux desktop controls

[GROV-147](https://torfstack.atlassian.net/browse/GROV-147) keeps service retry available until both the service and profile owner are active. An isolated systemd test double simulates an immediate exit, a successful retry and a running service with unverified ownership. Chromium checks the controls before and after retry.

[GROV-4](https://torfstack.atlassian.net/browse/GROV-4), [GROV-10](https://torfstack.atlassian.net/browse/GROV-10) and [GROV-11](https://torfstack.atlassian.net/browse/GROV-11) add [settings and scheduling controls](spec/000023-desktop-controls-design.md). Use matching desktop and daemon builds with a newly provisioned desktop profile. The isolated Linux user-manager test covers settings and pause/resume with a fake Drive provider. Live Google reauthorization and visual tray testing remain unverified.

## Hosted CI

[GROV-9](https://torfstack.atlassian.net/browse/GROV-9) removes hosted macOS jobs from PRs and main pushes. [Decision 23](decisions/0023-linux-hosted-ci.md) records Linux coverage and manual native checks.

## Desktop transfer visibility

[Issue #43](https://github.com/torfstack/grove/issues/43) adds [transfer counts and recovery details](spec/000022-desktop-visibility-design.md). The [GROV-2 live run](TESTBED.md#live-linux-desktop-acceptance-on-2026-12-26) verified recorded status and a conflict in the reopened window. The private test bus could not display the live service state.
CI installs all pinned tools with the built-in GitHub token during mise setup. CodeQL installs only Go and invokes it directly to avoid unauthenticated release lookups later.
Review fixes include planned conflict transfers, probe recovery paths and timestamped historical labels. Update the daemon and desktop together because older readers can reject the new pending field during transfers.

## Linux desktop sync direction

[Issue #41](https://github.com/torfstack/grove/issues/41) adds [direction selection](spec/000021-desktop-direction-design.md) and resumable initial download. GROV-2 verified both Google grants, selective download, interrupted initial population and retry, and background upload after desktop exit using the setup backend and disposable user services.
Review fixes require explicit Google write scope and invalidate editable drafts when direction changes. Older desktop binaries cannot manage the new record. Pre-alpha rollback migration is out of scope. Use the matching desktop to manage the service.

## GitHub review workflow

[Issue #45](https://github.com/torfstack/grove/issues/45) pilots [Codex reviews](decisions/0021-codex-reviews.md).
Codex completed the review of `6d1f1c0` on PR #46 with no findings. The repository configuration for CodeRabbit has been removed. GitHub App access is managed separately by the account owner.

## Linux XDG configuration and state paths

[Issue #38](https://github.com/torfstack/grove/issues/38) tracks consistent
Linux config, state, and systemd paths. [Spec 000020](spec/000020-linux-xdg-paths-design.md)
defines the implemented layout. The user confirmed that pre-alpha
desktop profiles need no compatibility or migration. New setup still
supports interruption recovery. Desktop packaging in issue #37 is deferred.
The desktop saves its profile and registry paths before preparation and pins
the daemon registry in the generated config. The user-service template uses
the manager's XDG configuration root.

[PR #39](https://github.com/torfstack/grove/pull/39) received its initial
CodeRabbit review on `7c23246`. The two findings were addressed by resolving
the profile path before recording it and documenting the same XDG fallback
for unit removal and installation. The hosted macOS run exposed two test
fixtures using noncanonical temporary paths. Both fixtures are corrected.
Local pinned formatting, lint, offline and race checks, native build, and the
disposable systemd user fixture passed on the implementation. No live Drive
test ran.

## Linux desktop tray integration

[Spec 000018](spec/000018-linux-desktop-tray-design.md) is implemented on
`feat/linux-desktop-tray`, based on merged PR #33. The window and tray share
one desktop process, with optional Sway tray-only launch. Sync keeps its own
user service. See the [implementation plan](implementation-plans/000018-linux-desktop-tray-plan.md).

The independent review found a lost activation during window startup,
inconsistent parsing of duplicate tray-only launches, and a successful exit
code on Wails startup failure. The implementation buffers activation until
window readiness, forwards the parsed mode, and propagates startup errors.

Isolated Sway and Waybar acceptance verified the stopped icon, tray-only
launch, duplicate launches, close-to-tray, opening and quitting through
D-BusMenu, watcher restart, no-host exit, and standalone tray contention.
The tray regression verified that Open and Quit submit no service job.
A separate disposable real systemd fixture completed multiple sync cycles
with a synthetic provider. Window/menu and real-manager behavior were
verified separately. No live Drive access was used.

Pinned format, lint, offline and race checks, desktop-tagged race tests,
and the native Wails build passed. The Wails dependency emitted existing
GTK X11 deprecation warnings during the build.

[PR #34](https://github.com/torfstack/grove/pull/34) received its initial
CodeRabbit review on `3a4bee6`. The sole finding was addressed by keeping an
Open request pending only until its window callback runs. A terminal tray
failure can now exit a hidden desktop after a completed open. The tagged
regression checks that startup activation remains protected until dispatch
and releases the guard afterward.

## Upload MIME normalization

[Issue #35](https://github.com/torfstack/grove/issues/35) covers successful
binary creates whose Drive-assigned MIME type differs from the generic
upload request. Newly created ordinary files and existing pending create
journals can accept this normalization after verifying remote identity,
the operation marker, and staged bytes. Folder, Google-native object, and
existing-file update handling remain strict. Offline regression coverage
exercises fresh create and recovery. No live Drive test ran.

[PR #36](https://github.com/torfstack/grove/pull/36) received its initial
CodeRabbit review on `4f7024a`. Its test finding was addressed by exercising
native-object and folder rejection from a generic-binary journal. The review
also flagged the `AGENTS.md` workflow as outside issue #35. The workflow
stays in the PR at the user's request.

## Linux desktop setup and status

2026-12-01. The user approved [spec 000017](spec/000017-linux-desktop-design.md)
for the first Wails desktop milestone. The
[implementation plan](implementation-plans/000017-linux-desktop-plan.md) uses
upstream `08bc983` as its baseline. [Issue #32](https://github.com/torfstack/grove/issues/32)
tracks the work. The branch implements sign-in, paginated My Drive browsing,
selective and whole-root setup, systemd startup and login enablement, and an
offline status view. The window and daemon run independently.

The independent review identified seven issues covering stale or reopened
folder choices, reconnect, failed destination reservations, overlap with
service files, and profile and service ownership. These are addressed in
the implementation. The disposable real user-manager test verified both
login choices, process and lease identity, and two cycles with a synthetic
provider. The native sign-in screen rendered in an isolated Sway session and
the window closed cleanly. Pinned formatting, lint, offline and race tests,
and the native desktop build passed.
Authenticated desktop acceptance remains pending explicit enablement of the
dedicated test account. See [TESTBED](TESTBED.md#linux-desktop-setup-acceptance).

[PR #33](https://github.com/torfstack/grove/pull/33) received its initial
CodeRabbit review on `c4b2213` (28 files selected). The five inline findings
and two review-body suggestions are addressed. The fixes verify the systemd
unit search path before installation, preserve literal paths, check the
current service PID against the profile lease before and after login
configuration, protect fixture files on unconfirmed shutdown, reuse folder
lookups per render, and mark the combined Sway acceptance sequence open.
Fresh hosted checks on the fixed head are the merge gate.

## Selective folder sync

The isolated implementation checkout supports initial download-only selection
through repeatable `grove sync --include-folder` flags or
`--include-no-folders`. The `grove folders` command lists selectable IDs. Selected IDs are validated and persisted before
transfer. Tests cover four top-level folders out of seven, excluded local
symlinks, and interrupted initial sync resuming from the saved selection.

The `grove select-folders` command validates and replaces the selection under
the daemon lease and profile lock. Downloads preserve excluded local files
and their baselines. Re-selection restores missing retained files when a
complete scoped listing confirms the same Drive identity at the same path
and the local parent is intact. A revision-bound download journal keeps the
old baseline until verified publication. Initial and newly selected subtrees
become active after successful population and a durable state save.

Retained local edits, new local files, occupied paths, remote removals and
missing tracked directories block download reconciliation without changing
either copy. Selective profiles still need durable conflict records and
explicit resolution commands for these cases. Automatic structural moves in selected folders and live acceptance remain open. See [spec 000016](spec/000016-selective-folder-sync-design.md) and its
[implementation plan](implementation-plans/000016-selective-folder-sync-plan.md).

Formatting, lint, and the full offline and race suites pass with dedicated
temporary fixture directories. Live Drive verification remains pending.

CodeRabbit reviewed PR #30 at `2fb87fb`. The branch removes the obsolete
status paragraph and checks the test's root close error. Folder discovery
omits ambiguous sibling paths and their descendants, while selected scans
still reject duplicates in scope. Two-way sync accepts a reconciled explicit
full-root selection. CLI tests distinguish default, empty, included and
conflicting initial selections. The broader selective-sync implementation
remains in progress.

## macOS desktop integration

PR #25 implements the optional macOS LaunchAgent and independent menu-bar companion on the foreground daemon merged in PR #23. [Spec 000015](spec/000015-macos-desktop-design.md) and its [plan](implementation-plans/000015-macos-desktop-plan.md) record the contract. The tray does not bootstrap an unloaded plist; the user loads it manually. Stop targets and unloads the verified service, so starting after Stop requires manual loading again. Login start is a separate opt-in.

The independent review's parser, target safety, login opt-in, action queue, profile identity and menu refresh findings are fixed. The initial CodeRabbit review on `73a6957` found three valid fixture issues; all were fixed without requesting another review. Linux and macOS CI passed on `5ae859d`, including format/lint, offline/race tests, rendered plist checks, native app build and Linux cross-builds. CodeQL and dependency review passed. The launchd fixture uses a sleep process with a test-owned lease; it does not prove graceful `groved` shutdown under launchd. Interactive macOS desktop and login acceptance remain outstanding. No live Drive test ran for this slice. See [TESTBED](TESTBED.md#macos-desktop-integration).

## macOS daemon work

2026-10-28: PR #21 merged as `357f239`; final Linux and security checks passed. The user approved the macOS foreground daemon in spec 000013 and requested a branch. Implementation merged in PR #23 at `e326049`; the paired implementation plan is `implementation-plans/000013-macos-daemon-plan.md`. Secure Unix configuration opening and signal handling now include macOS, and unsupported local watching is rejected before startup. Native process and cross-process lease tests passed, including fake-provider remote polling. Formatting, lint, full native offline and race suites, native build and final Linux cross-build passed. An independent review found no runtime defects; FIFO and early rejection coverage and stale roadmap wording were addressed. Foreign-owner rejection was not exercised with another account, and no live Drive test ran. A pre-existing status test fixture used noncanonical macOS temporary paths and was corrected. PR #23's initial CodeRabbit review completed on `0cb752d`, with two valid documentation findings, both addressed by clarifying macOS periodic sync and Linux-only watching. Linux CI and security checks passed on the final merged head. No second review is requested.

## Linux desktop tray implementation

The user approved spec/plan 000014 and native execution. `grove-tray` is
implemented on `feat/linux-tray` in the managed worktree, with offline status,
StatusNotifierItem/D-BusMenu, distinct icon states, and optional validated
systemd user-service controls. All six slices and the independent
whole-change review are complete. The review of `ac1ec50` found four Important
issues, with no Critical or Minor issues. All four were reproduced by failing
regressions and fixed: busy startup with history cannot advertise normal health
before profile validation; delayed service job results retain correlation;
requested startup cancellation stays graceful; and Stop remains available for a
validated active service even if profile inspection is unavailable. Fresh full
offline/race/lint/build checks pass after those fixes. No rereview was requested.

Pinned formatting, lint (0 issues), full offline/race suites (13 packages),
module verification, all three Linux builds and both existing Darwin arm64
cross-builds pass. Local checks used the exact pinned task equivalents to avoid
the recorded host mise cleanup issue. Actual-binary lifecycle/fake-provider
daemon tests pass. Isolated Sway 1.12/Waybar 0.15.0 acceptance visually verified
icon, tooltip, menu, state transitions, watcher restart and tray-only quit. A
root-menu-property warning found by the host was reproduced and fixed before
the fresh warning-free run. The actual systemd adapter also validated/started/
stopped a unique disposable runtime service, observing active/inactive leases.
No service was enabled; lingering and ordinary desktop config were unchanged.
Owned service/desktop fixture artifacts were cleaned; no live Drive access ran.

A second independent tray host is unavailable, so broader tested compatibility
is not claimed. Login/autostart remains untested; the desktop-entry template
validates statically. Repeatable gates and limits are in
[TESTBED](TESTBED.md#linux-desktop-tray-acceptance). [PR #21](https://github.com/torfstack/grove/pull/21) merged into `main` at `357f239`.
Final-head CI exposed a timing race in the SIGTERM process test: it could signal
after item registration but before the initial status publication. The test now
waits for the published state before sending SIGTERM, and the event loop exits
cleanly when cancellation races with queued observations. The lifecycle test
passed 30 repeated runs; full lint, formatting, offline and race suites passed
locally. Fresh hosted checks are pending for the fix. Linux CI, CodeQL
Go/Actions and dependency review passed on reviewed publication head `4b0bcf9`.
Automatic CodeRabbit review was skipped because the repository
has fewer than ten stars; the manually requested initial full review completed
on `7499f6c..4b0bcf9`, processed all 36 eligible text files, and reported no
actionable findings or concrete merge-blocking issue. Its full summary and
walkthrough were retrieved and assessed; submitted-review records, inline
comments and GraphQL review threads are all empty. The 20 icon files and go.sum
were filtered by the reviewer; local icon/runtime and Go module checks cover
those artifacts. No second review was requested. Final documentation-head CI is
passed before the feature merge.

## macOS daemon design

The approved slice is a foreground periodic `groved` runtime on macOS,
without local filesystem watching or launchd integration. The design is in
[spec 000013](spec/000013-macos-daemon-design.md); implementation merged in PR #23 at `e326049`.

## Authenticated systemd acceptance

`TestDaemonSystemdDownloadLive` passed three times on 2026-10-25 (67.74s,
67.51s, and 67.02s), then passed three times on the PR branch on 2026-10-26
(67.77s, 68.06s, and 71.14s), using the dedicated test account and the actual
user systemd manager. Each run
used a unique `groved@` instance and disposable profile, downloaded an owned
remote fixture mutation verified independently, completed a no-op cycle,
reported active/inactive ownership through offline status, stopped gracefully,
and cleaned fixture-owned remote data. The test removed its unique config,
drop-in, and temporary template when created; private run artifacts were also
removed. No service was enabled and lingering was unchanged. Logout/boot behavior
remains untested. Details and the repeatable gate are in
[TESTBED](TESTBED.md#systemd-user-service-acceptance).

The new gated acceptance test passes its explicit live run. Pinned `gofmt`,
`golangci-lint` (0 issues), and the full offline Go suite pass with the required
filesystem/loopback access. Initial sandboxed suite execution was blocked by
loopback and private-path restrictions; the approved unsandboxed rerun passed.
CodeRabbit's completed review found the test inherited an infinite stop timeout;
the disposable unit now sets 15s and the test asserts systemd loaded that bound.
Its sole finding was fixed in commit `cb2e155`; no second review was requested.
[PR #20](https://github.com/torfstack/grove/pull/20) merged into `main` at
`7499f6c` on 2026-10-26 after Linux CI, CodeQL Go/Actions, and dependency review
passed on final head `1d14bea`.

## Remote change detection implementation

[Spec 000012](spec/000012-remote-change-detection-design.md) and its
[paired plan](implementation-plans/000012-remote-change-detection-plan.md) are
implemented on `feat/remote-change-detection` in `/tmp/grove-live-watch-acceptance`.
The user authorized the direction and delegated routine choices; decision 0012
records opt-in intervals, account-wide hints, ephemeral cursors, bounded checks
and serialized API work. Tasks 1–5 pass their normal/race checks and real-process
acceptance. No engine mutation rules or dependencies changed.

Explicitly enabled dedicated-account acceptance passed in 115.697s on 2026-10-25:
remote changes 73.73s (independent download verification in 12.40s), local watching
41.96s (independent upload verification in 7.30s). Both used actual binaries,
ten-minute periodic intervals, settled no-op checks, offline status, SIGTERM,
and fixture-owned cleanup. Remote live acceptance enables local watching for
explicit later no-op requests; remote-only behavior is separately verified with
fake-provider real processes. No credentials, cursors, generated IDs or synced
contents were printed. Periodic live regressions also passed in 110.647s (download 68.34s, upload
42.30s), each with independent verification, no-op checks, shutdown and owned
cleanup. Final formatting, lint (0 issues), all eleven offline/race packages,
both Linux builds and macOS arm64 cross-builds pass. Relative documentation links
and diff checks pass. PR #19 merged into `main` at `f6d23b5` on 2026-10-25;
final Linux CI, CodeQL Go/Actions, and dependency review passed on the merged
head. The primary checkout is synchronized with `origin/main`.

## Remote detection review and final acceptance

CodeRabbit completed its initial review of PR #19 at `75892e3`; its summary,
inline comment and review thread were retrieved. Its sole finding was valid:
the current-status paragraph still claimed no implementation. That sentence is
corrected; the sequential implementation history remains intact.

Independent review found a cleanup race: releasing the remote-check gate before
publishing a fatal cleanup error could let queued engine work begin. The daemon
now cancels its shared lifetime while still holding the gate. A deterministic
regression reproduced the failure for remote-only and combined sources before
the fix. Native reconciliation also skips an already canceled lifetime, preserving
the original fault. A minor live-harness correction captures the post-write
attempt boundary after WriteFile succeeds, retaining the earlier latency clock.

Fresh actual-binary acceptance after these fixes passed in 161.388s: remote
74.74s (independent download 12.70s), periodic upload 43.13s, and watcher upload
43.51s (independent upload 7.96s). All verified content, no-op stability, offline
status, shutdown and fixture-owned cleanup. Earlier periodic-download acceptance
remains valid. Final pinned formatting, lint (0 issues), all eleven offline/race packages,
Linux builds and both macOS arm64 cross-builds pass after the fixes. CodeRabbit's
completed review found one valid status-wording issue, which was fixed; no
second review was requested. PR #19 merged into `main` at `f6d23b5` after all
final-head checks passed. Non-Linux runtime, network filesystems and
authenticated systemd boot/logout remain outside this acceptance.

## Live watcher acceptance and remote detection

The user explicitly enabled dedicated-account live watcher acceptance. The first
run exposed a harness observation race: an immediate no-op follow-up can replace
the upload's historical counters before the test observes waiting status. Retained
baseline data proved the expected edit committed, with no pending transaction;
all nine owned fixture objects were cleaned. The test now waits for a completed
attempt started after the edit, then independently verifies Drive bytes rather
than relying on transient counts. No production behavior changed.

The fresh actual-binary rerun passed in 42.888s; upload content was independently
verified in 7.50s against a ten-minute periodic interval. Subsequent no-op cycles
preserved file hashes/mtimes, offline status and SIGTERM shutdown passed, and
fixture-owned cleanup completed for both runs. Tokens and generated Drive IDs
were not printed. The user authorized remote change detection as the next slice;
[spec 000012](spec/000012-remote-change-detection-design.md) and
[paired plan](implementation-plans/000012-remote-change-detection-plan.md) are
prepared under the standing autonomous workflow. Agent choices are opt-in
remote_poll_interval (minimum 10s), account-wide My Drive hints, ephemeral cursor,
10s bounded checks serialized with engine work, historical check status and the
unchanged full-scan safety net. The builder check found no consequential gaps.
Native implementation followed six tasks; the sections above record the implemented behavior and acceptance results.

## Dependency and record refresh

[PR #18](https://github.com/torfstack/grove/pull/18) refreshes compute metadata
v0.3.0 → v0.10.0, pflag v1.0.9 → v1.0.10, mise-action 5.2.1 → 5.2.3, and
CodeQL action 4.39.0 → 4.39.1. Action pins are immutable and aligned. Metadata's
Go 1.26 and x/sys v0.46 minimums remain below Grove's existing pins. Direct Go
dependencies and pinned Go/lint/gh tools were current; no open Dependabot alerts
or dependency PRs were reported at audit time. Unused module-graph entries were
not independently upgraded. No authentication, profile, or sync behavior changes
are intended.

Module verification, formatting, lint (0 issues), full offline/race tests, both
Linux builds, macOS arm64 cross-builds, and documentation/diff checks pass.
Pinned task-equivalent commands ran directly to avoid unrelated host mise
cleanup; hosted CI runs the existing mise tasks. All hosted Linux/security checks
passed on `474e914`. The independent read-only review found no issues.
CodeRabbit's completed full review of `b6f2ad0..474e914` selected all nine
reviewable files and reported minimal merge risk with no actionable findings.
Its complete summary, submitted reviews, inline comments, and GraphQL threads
were retrieved; the latter three are empty. go.sum was filtered by CodeRabbit
and is verified by Go tooling. No second review is requested under decision
0009. PR #18 tracks final documentation-head checks and authorized integration.

Current product/architecture/roadmap and spec statuses now distinguish merged
multi-candidate conflicts (PR #9), deletion propagation (PR #10), and watching
(PR #17) from genuinely deferred work. Historical session narratives below are
retained. No new requirements or product decisions were introduced.

Environment note: an initial mise invocation unexpectedly removed the older
host-global Codex 0.163.0 installation. Subsequent work uses pinned binaries
directly to avoid unrelated host cleanup; no project tool pins changed.

## Systemd user integration

PR #16 is now merged into main at `23c583b` (2026-10-24); GitHub merge
state was confirmed and origin/main refreshed. The implementation/review
narrative below is historical and its no-merge-authorized wording is superseded
by the user's completed merge.

## Local watching

[Spec 000011](spec/000011-local-watching-design.md) and its
[implementation plan](implementation-plans/000011-local-watching-plan.md) are
approved and implemented. Opt-in `watch_local` defaults false; Linux native
hints request debounced sequential shared-engine attempts while periodic scans
continue. Configuration/status, scheduling, recursive coverage, lifecycle,
process acceptance, and gated live harness/operator docs are complete.

All local fmt/lint/offline/race/build checks pass, including the dependency-
integrated tree and regression-backed shutdown/attempt-classification fixes.
Both binaries cross-build for macOS arm64. The independent review's two
Important findings are fixed; CodeRabbit's completed initial review of `9fb0c84`
selected all 31 files and found no actionable issues, comments, or threads.
[PR #17](https://github.com/torfstack/grove/pull/17) merged into main at
`b6f2ad0` on 2026-10-24 after all final-head CI/security checks passed. The user authorized publication, one completed CodeRabbit review,
fixes, passing CI, and merge, followed by continued bounded work.

Authenticated local watching passed on 2026-10-25: the actual-binary test
completed in 42.888s, independently verified the watch-triggered upload in 7.50s,
checked no-op content/mtime stability, offline status, SIGTERM, and owned cleanup. Native descriptor churn is
covered without forcibly injecting kernel descriptor reuse. Network filesystem
reliability and non-Linux daemon runtime are not claimed. Native registration
requires `/proc/self/fd`; fatal watch/root errors stop visibly.

Dependency maintenance is complete: PR #11 merged at `002a20e` and PR #14 at
`750ba2a`, each after its completed review and fresh passing checks. The primary
checkout is on main; original design-only drafts are preserved in a named stash.
Detailed implementation, review, verification, and integration history follows.

## Systemd implementation and verification history

PR #15 is merged into main at `63de937`; its review and verification history
below is historical. The user approved spec and plan 000010 for native execution.
The template and guide are implemented on `feat/systemd-user-service`:
[operator guide](../contrib/systemd/README.md),
[spec](spec/000010-systemd-user-service-design.md),
[plan](implementation-plans/000010-systemd-user-service-plan.md), and
[decision 0010](decisions/0010-systemd-user-service.md).

Full offline tests and both native builds pass. Systemd 262.1 validates the
copied template plus executable override without diagnostics; the unmodified
vendor command reports the expected missing `/usr/bin/groved` in this source
checkout. Runtime-only helper units verified path quoting, literal escaped
instances, journal output, effective lifecycle settings, delayed graceful stop,
and no automatic restart after failure. Actual groved rejected a disposable
invalid config with a sanitized journal error and stayed failed without token
or network access. The exact guide setup refused a second installation without
changing existing files; real-daemon signal/exclusion process tests also pass.
All acceptance units/state were removed, no service was enabled, and lingering
was untouched. See [TESTBED](TESTBED.md#systemd-user-service-acceptance) for details.

Initial sandbox test attempts failed because cache writes, filesystem inspection,
and loopback listeners were blocked. Successful verification used a temporary
Go cache and approved escalation. No Go code changed. Authenticated sync under
systemd and logout/boot/linger behavior were not tested. The independent
whole-change review found one Important issue: unit installation ignored custom
XDG_CONFIG_HOME. The guide now uses the effective user-unit directory while
retaining the approved fixed Grove JSON location. A reproduced failing guide
check passes after the fix for default/custom config homes with spaces, and
repeat setup preserves files. No Critical/Minor findings remain. Review accepted
the recorded synthetic-home, in-place-branch, and configuration-validation
choices. Live systemd sync, real boot/logout/linger, a separate account with
spaces in its home, distribution packaging, and non-Linux integration remain
explicit verification/scope limits. PR #16 publication and hosted-review progress
are recorded below; no merge is authorized.

## Release status

Grove is `pre-release`, with zero deployed users. Earlier-release compatibility
and migrations are outside the current scope. The durable switch is the
release-status line in [AGENTS.md](../AGENTS.md#release-compatibility): change it
to `live`, or tell the agent Grove is live, to require compatibility and migration
planning. Current-run data safety and interruption recovery remain required.

## Established

- Project name: Grove; language: Go (the user has more experience with Go).
- Repository: `git@github.com:torfstack/grove.git`; Go module:
  `github.com/torfstack/grove`.
- Linux first; Windows and macOS later.
- One-shot `grove` CLI and later `groved` daemon sharing the sync engine.
- Development tooling tracked in `mise.toml`.
- Repeatable Drive fixtures and opt-in live integration tests are agreed.
- `grove auth` is implemented with Cobra and golang.org/x/oauth2. It supports
  read-only or explicit read-write access, browser login with loopback callback,
  PKCE/state validation, cancellation, and atomic private token storage.
- Offline tests cover CLI validation, fake-provider OAuth, invalid and concurrent
  callbacks, cancellation, token persistence, and save failure preservation.
- Formatting, vet, offline tests, race tests, and builds are configured in mise.
- golangci-lint 2.14.0 is pinned in mise with an explicit five-linter rule set
  and gofmt checks. `mise run lint` checks production and test code.
- A minimal Linux GitHub Actions workflow runs lint/formatting, offline tests,
  race tests, and build on pull requests and pushes to main. GitHub CLI is pinned
  in mise for PR management.
- Dependabot alerts and security updates are enabled. Secret scanning and push
  protection were already enabled and were verified through the GitHub API.
- Dependabot weekly version updates for Go and Actions, CodeQL for Go and Actions,
  and high/critical dependency review are prepared in PR #1. Version-update
  schedules become active after merging the configuration to main.
- CodeRabbit advisory review configuration is prepared. The user has no paid
  Copilot plan; use CodeRabbit's free reviews for this public repository instead.
  Its GitHub app is installed; an initial skipped-review notice showed the
  repository configuration was loaded. Main is explicitly enabled for reviews.

## Completed initial download sync

Fixture tooling and initial download sync are implemented together on
`feat/initial-sync`, following approved [spec 000002](spec/000002-initial-sync-design.md)
and its [plan](implementation-plans/000002-initial-sync-plan.md). Native execution
completed private records/locks, persistent OAuth refresh, Drive HTTP access,
fixture lifecycle, deterministic planning, rooted downloads and recovery, CLI
wiring, and the opt-in live suite. Offline and race tests, lint, formatting, native
build, and Linux cross-build passed. Dedicated-account live acceptance passed on
macOS on 2026-10-10: seed, inspect, sync, independent verification, no-op repeat,
and fixture-owned remote cleanup. Token contents were not printed. Whole-branch independent
review found three valid issues (filesystem-alias exclusion, refresh redirects,
and fixture root ordering); regression tests reproduced them and all are fixed.
[PR #5](https://github.com/torfstack/grove/pull/5) is merged into main at `2805575`. Linux CI and security
checks passed on the original implementation. CodeRabbit's three findings are
fixed: fixture cleanup now processes the root last, destination preflight checks
hardlink publication support, and the auth exclusion test reaches the token lock.
Formatting, lint, offline tests, and race tests passed after these fixes. Latest
main (Dependabot PRs #2–#4) is merged into the branch. Linux CI, dependency review,
CodeQL, and CodeRabbit passed on `29e775e`. CodeRabbit's latest review generated no
actionable comments and marked the three original threads resolved. Live
acceptance passed with the user; PR #5 is merged.

The user previously placed Desktop OAuth credentials at ~/google_client_secret.json.
Dedicated test-account browser authentication succeeded. The initial auth
implementation and Linux CI from
[PR #1](https://github.com/torfstack/grove/pull/1) are merged into main.
Requirements and design specs live in `docs/spec/`. Implementation plans live in
`docs/implementation-plans/` and reuse their corresponding spec's six-digit number.
Authentication and sync token sessions now share advisory locking. Token writes
remain atomic, and concurrent writers for a token or sync profile are refused.

## Incremental download sync

Approved spec 000003 and its plan are implemented and merged into main through
[PR #6](https://github.com/torfstack/grove/pull/6) at `69768d6`. The engine now
plans remote additions, content updates, metadata-only changes, and safe file/
folder moves. Persisted local hashes detect conflicts before new operations.
The original version-1 migration was retired in [issue #155](https://github.com/torfstack/grove/issues/155).
Transfers, recovery, baseline persistence, replacements, and subtree moves have
focused boundaries within the existing engine. No second engine or generic
workflow framework was added.

Offline tests cover real HTTP fixture mutation → inspect → incremental sync →
independent verification → no-op → owned cleanup; journal-save interruption,
malformed records, local conflicts, remote changes during download, and filesystem
case aliases also have regression coverage. Independent review found temporary/
probe ownership gaps, a pending-path collision, and superficial migration tests.
These are fixed with persisted artifact identities, verified-stage hash checks,
collision validation, and actual version-1 recovery/save-failure tests.
Formatting, lint (0 issues), full offline/race tests, native macOS build, Linux
amd64 cross-build, and diff checks pass after the review fixes. Dedicated-account
live acceptance passed on macOS on 2026-10-10 using the explicitly authorized
test token: incremental sync in 83.43 seconds, initial sync in 41.06 seconds,
and the complete live suite in 124.938 seconds. Both workflows verified content,
no-op repeats, and fixture-owned remote cleanup. Token contents and generated
Drive IDs were not printed. Linux live integration remains untested.
Linux CI passed lint, offline tests, race
tests, and the CLI build on `d30b2bf`; dependency review and CodeQL also passed.
CodeRabbit's four findings are fixed: stale untouched intents, direct x/sys
dependency classification, and two documentation inconsistencies. Its completed
follow-up review of `d30b2bf` generated no actionable comments and reports the
earlier concerns resolved. Final documentation commit `21581e1` also passed Linux
CI, dependency review, CodeQL, and CodeRabbit, with no new actionable comments.
Live-acceptance documentation commit `c5f12a3` passed Linux CI, dependency review,
CodeQL, and CodeRabbit with no new actionable comments. One original move-recovery
thread still shows open despite that summary; its requested changes are present
and verified. No replies or
manual thread-resolution actions were posted.

Known recovery limitation: a crash after exclusive artifact creation but before
its ownership record is durable preserves the artifact and stops recovery for
manual inspection. CodeRabbit retained this nonblocking reliability concern,
consistent with the accepted ownership-safety boundary. Recovery controls in
spec 000005 handle recorded upload transactions; reconciliation of unrecorded
artifacts remains deferred.

## Approved local upload sync

Implementation of approved [spec 000004](spec/000004-local-upload-design.md) is
complete for the current scope on `docs/local-upload-design`, following its
paired plan. Grove now has an explicit `grove sync --two-way` path; the normal
path remains read-only. The shared engine uploads local edits when Drive's head revision and modification time
match the saved baseline, persists the new revision as the next baseline, and
uploads a later local edit on a subsequent run. It also has durable `ask` conflict
candidates, profile policy/list/resolve service operations, and CLI controls for
`ask`, `keep-local`, and `keep-cloud`.

The engine detects remote changes before upload, captures a single post-preflight
competing revision into a durable conflict, and supports `ask`, `keep-local`, and
`keep-cloud` through profile service methods and CLI commands. The opt-in live
acceptance passed on macOS: an ordinary upload, a later local edit, a remote
write injected during upload, independent verification of the preserved revision,
and cloud-side resolution back to Drive. The focused live test used the dedicated
test token and fixture-owned remote data; cleanup completed. The broader
`mise run test-live` passed incremental sync, current-head
pinning, conditional-upload probing, and upload/race recovery, but the initial
sync case hit a transient fixture transport error during cleanup. A standalone
retry then failed while seeding; its partial fixture was cleaned successfully.

Live testing also fixed the initial empty `pageToken` that Drive rejected with
HTTP 403 `pageTokenExpired`. Drive rejects unpinning an old revision after it
becomes non-head, so successful uploads and captured conflict revisions retain
their keepForever pins. The 200-pinned-revision per-file quota is therefore a
lifetime limit; Grove fails closed when full. Pinning can increment Drive's
metadata version without changing its content revision, so version-only increases
are allowed when head revision, modifiedTime, size, MD5, identity, and path still
match. Multiple simultaneous post-preflight candidates remain pinned and
journaled, but are not yet exposed for interactive resolution. Linux live runtime
acceptance remains untested; Linux amd64 cross-build passed.

Final local verification on 2026-10-10: `mise run fmt`, `git diff --check`,
`mise run lint`, `mise run test`, `mise run test-race`, native build, and Linux
amd64 cross-build passed. The full live-suite limitation above remains open.

Live suite rerun on macOS on 2026-10-12 using the dedicated token and a fresh
private run directory: incremental sync, current-head revision pinning, the
conditional-write probe, and two-way upload/concurrent-revision recovery passed.
Initial sync failed because Drive reported a changed metadata version while
identity, parents, content hash/size, ownership, and trashed status still
matched. The conditional-write probe confirmed Drive accepted a stale version
condition with HTTP 200; it restored the competing content and cleaned its
fixture. The failed initial-sync fixture was cleaned with the ownership-checked
CLI. Token contents and generated Drive IDs were not printed. Initial-sync live
verification remains unresolved; Linux live runtime remains untested.

The preexisting status correction recording PR #6's merge was committed as
`9ba3d41` on the design branch.

[PR #7](https://github.com/torfstack/grove/pull/7) is merged into main at `f58620d`. Linux CI,
dependency review, and CodeQL passed on `2bd237d`. CodeRabbit reviewed that commit
and posted seven findings. Six are addressed in the current follow-up: correct
HTTP status reporting, upload-specific version-only recovery, pending unsupported
local choices for independent additions, upload counts, cloud-resolution baseline
timestamps, and preservation of pre-existing revision pins. Journals without
recorded pin ownership preserve the pin conservatively.

The suggestion to discard an uncertain upload/create intent after observing an
old head or a missing allocated ID is declined: neither observation proves a
potentially in-flight request has settled. Discarding the identity could authorize
a blind update or a duplicate create. Regression tests verify retained journals
and stages for those observations. Operator reconciliation remains follow-up
work; such profiles can remain blocked when no conclusive result appears.
Follow-up verification on 2026-10-11 passed formatting, diff checks, lint,
offline tests, race tests, native build, and Linux amd64 cross-build. The live
initial, incremental, pinning, and upload/conflict-recovery scenarios passed.
The aggregate suite failed in the conditional-write probe's metadata read; its
standalone retry reached cleanup and failed with a transport error. Retained
fixtures were cleaned successfully with the ownership-checked CLI. Hosted checks
passed on `c76dcb5`; its review raised the legacy-compatibility finding addressed
in the review scope update below.

## Verification

Dependabot PR #2 now pins CodeQL `init` and `analyze` to the same revision,
`24c54180a607b1449ed407dd24f251e4e9147c8d`, addressing CodeRabbit's finding
about unsupported mixed versions. The workflow-only fix preserves existing
inputs, permissions, and Go tooling. Fresh hosted CI and CodeRabbit review are
pending after pushing the fix; inspect both before reporting readiness.

Agent PR workflow now requires waiting for CI and CodeRabbit, retrieving feedback,
and addressing valid findings before reporting readiness. CodeRabbit's docstring
coverage quota and generation suggestion are disabled to match our sparse-comment
policy; useful documentation feedback remains welcome.

Formatting, go vet, offline tests, and race tests passed. Native macOS and Linux
amd64 builds passed. The hosted CI workflow runs the offline suite on Linux;
see PR #1 for its current result. Real Linux browser integration is still untested.
A fresh code review found a callback response shutdown race; a regression test
reproduced EOF before the fix and passed afterward with race detection. Live
Google consent and the baseline Drive workflow are now verified on macOS;
Linux browser and live Drive integration remain untested.

## Repository housekeeping

Expanded `.gitignore` to cover Go build and test output, editor and local agent
state, OS metadata, and environment files while preserving existing project
credential and binary rules. Go source, module files, mise configuration, and
environment examples remain trackable. Verified with `git check-ignore` and
`git diff --check`; no Go code changed.

## Initial sync verification

Offline CLI HTTP integration demonstrates seed → inspect → sync → independent
verify → no-op repeat → cleanup with page size 2. Recovery tests inject journal
write failures at intent, transfer, verified-hash, and completion boundaries;
checksum/version changes, cancellation, and racing destinations fail safely.
Process tests exercise token/profile/destination exclusion on macOS; Linux runtime
coverage will run through CI. The Linux cross-build is compilation evidence only.
The live acceptance command and dedicated-token setup are documented in README.

The enabled live suite passed in 40.70 seconds using a dedicated local token.
Home contains a `.git/hooks` directory used by global `core.hooksPath`, so the
conservative outside-Git guard rejected the documented home paths. The successful
run used private temporary paths outside that marker. Its remote fixture objects
were trashed; local records remain private. An earlier sandboxed attempt failed
at the first create. Authenticated inspection found no matching remote object;
its pending record is retained because an absent listing does not resolve an
uncertain create. Token contents and generated remote IDs are not recorded here.

## Review scope update

The user confirmed that Grove has no deployed users. Removed the legacy-profile
compatibility changes from `b7f9730`; CodeRabbit's legacy revision-metadata finding
is declined as outside the agreed pre-release scope. Current-profile metadata
checks remain strict. The release switch and post-launch migration requirements
are recorded in AGENTS.md. Formatting, lint, offline tests, race tests, and diff
checks passed after removing the compatibility changes. Hosted CI and CodeRabbit
completed on `9226afc`. The latest review found a metadata-only change could
produce a duplicate ask-policy conflict on retry. A regression reproduced the
changed identity; conflict identity now excludes metadata version while retaining
content revision and fingerprints. A different revision still receives a distinct
identity. Formatting, lint, offline tests, race tests, and diff checks pass for this fix.
Hosted checks passed on `a541fe3`; CodeQL's first attempt hit an unauthenticated
GitHub API rate limit during mise tool setup, and the failed-job retry passed.
CodeRabbit's recent-review summary explicitly covers `9226afc` → `a541fe3` and
reports no actionable comments. It then automatically paused future reviews after
several reviewed commits. This documentation-only follow-up may therefore be
skipped; resuming future bot reviews requires an authorized GitHub bot command.

The earlier regressed-version suggestion is declined: uploads perform a fresh
Get and compare revision, timestamp, identity, and content before staging; matching
content with a different metadata version is deliberately allowed. A version
regression alone does not establish a content conflict. The uncertain-write
abandonment suggestion remains declined for the data-safety reasons above.
These two review threads remain open; no replies or manual resolutions were
posted. The same-path policy thread is now automatically resolved by CodeRabbit.

## Operator reconciliation

The user selected operator recovery after merging PR #7 and agreed a focused
`recovery inspect`, `recovery retry`, and `recovery export` scope. Approved
[spec 000005](spec/000005-operator-reconciliation-design.md) was approved by the
user on 2026-10-11. Retry processes only the pending transaction; export copies
verified staged bytes without abandoning uncertain intent. Force-abandon and
multiple-competitor selection remain deferred. Inconclusive requests can still
block indefinitely; this slice does not promise safe reset.

The user selected native execution of the
[paired plan](implementation-plans/000005-operator-reconciliation-plan.md).
Implementation is on `feat/operator-reconciliation`: offline structured diagnosis,
recovery-only retry, verified private stage exports, and CLI controls with
sanitized output. Retry verifies remote structure and independently downloaded
bytes before recording outcomes, reassesses anchored history without discarding
competitor obligations, and retains a durable retired journal through pre-send
cleanup. Export uses rooted copies and no-replace publication under profile,
directory and registry exclusion. It leaves the journal and source stage intact.

Regression tests exposed and fixed create-journal validation rejecting an empty
previous baseline and a verified result, plus safe error wrapping discarding
joined resource-close failures. Coverage includes unknown outcomes, partial and
changed stages, save interruptions, policy-independent conflict capture,
publication failures, source/parent replacement, output collisions, and concurrent
registration/profile exclusion.

Local verification on 2026-10-12 passed `mise run fmt`, diff checks,
`mise run lint` (0 issues), full offline tests, full race tests, native macOS build,
and Linux amd64 cross-build. The initial sandboxed baseline failed because cache
writes and local HTTP listeners were denied; the permitted retry passed.
No live tests ran. Linux live runtime acceptance remains untested. Independent
whole-branch review of `e860420` found five important issues; all five were fixed
in `6d89055` and covered by regression tests. The focused recovery tests, full
offline suite, full race suite, lint, native build and Linux cross-build passed
after those fixes. No additional independent review was run. The branch is
pushed to `origin` and PR #8 is open against `main`. CI passed on `c5dd8c6`.
CodeRabbit's completed review identified a possible export temporary-path
substitution immediately before publication. A regression test reproduced
publication of substituted bytes. Export now stages in a private directory and
links from its open directory handle. A follow-up review found that failures
opening the staging root could leave its empty directory; identity-checked
cleanup is now registered before opening it, and unsupported platforms stop
before staging. All required local checks passed after these fixes. If the
directory identity itself cannot be read, cleanup avoids removing an unverified
path; this rare error can leave an empty private directory.
CodeRabbit then found that a directory-handle close failure after successful
publication could be reported as if no output existed. Publication success is
now tracked separately from close errors, with a regression that verifies the
exported bytes and published flag. Formatting, lint, full offline tests, race
tests, native build and Linux cross-build passed. Fresh CI, CodeQL, dependency
review, and CodeRabbit all passed on `5ff663b`. CodeRabbit's review covered
`98009ef` through `5ff663b`, reported no actionable comments, and resolved the
temporary directory thread. On head `d118fdc`, CI, CodeQL, dependency review,
and the CodeRabbit status check passed. The user authorized a manual
`@coderabbitai review` request. CodeRabbit reported that the review finished,
but its incremental system does not re-review already reviewed commits; the
documentation-only commits were skipped as similar to previous changes. No new
inline comments or review threads were posted, and the existing code findings
remain addressed. PR #8 merged into `main` at `24e2ebb`. The rare Lstat
ownership-unknown cleanup case is recorded above.

Multiple conflict candidates are being implemented on branch
`feat/multiple-conflict-candidates` from the approved [spec 000006](spec/000006-multiple-conflict-candidates-design.md)
and [implementation plan](implementation-plans/000006-multiple-conflict-candidates-plan.md).
Tasks 1–3 are committed as `3352fd3`, `6f7289e`, and `cfcbf49`; their focused
sync-engine suites passed. Task 4 is committed as `02e1611`; focused CLI and
sync-engine conflict/recovery tests passed. Full local verification passed on
macOS: `mise run fmt`, `mise run lint`, `mise run test`, `mise run test-race`,
`mise exec -- go build ./...`, and `GOOS=linux GOARCH=amd64 mise exec -- go build ./...`.
The live Drive suite was not enabled. PR #9 targets `main`. Its first CodeRabbit
review found a recovery-order bug: a newly discovered earlier revision could be
journaled after a later candidate and make state unloadable. The regression test
reproduced the issue, and captures are now inserted in stable order before each
journal save. The regression test reproduced the issue before the fix and now
passes. Full local checks passed again after the fix. On head `0f2be53`, Linux
checks, CodeQL, dependency review, and CodeRabbit passed. CodeRabbit's recent
review reported no actionable comments; it skipped the three changed files as
similar to the earlier review. The original recovery-order thread is outdated
and marked resolved by GitHub after the fix. The live Drive suite remains
disabled; Linux live acceptance is still for the Linux machine.

## Local deletion propagation

After PR #9 merged, the user selected local deletion propagation as the next
feature and approved the design direction: on explicit two-way sync, trash a
matching Drive item only when it still matches Grove's saved baseline; preserve
remote changes and surface a conflict. The first slice covers files and folders.
Approved [spec 000007](spec/000007-deletion-propagation-design.md) and its paired
[implementation plan](implementation-plans/000007-deletion-propagation-plan.md)
are implemented on `feat/deletion-propagation`. The planner now supports
missing tracked files and topmost folder subtrees, producing either a journaled
Drive Trash operation or a deletion tombstone when the remote state changed.
Trash confirmation distinguishes an explicitly trashed root from descendants
inherited as trashed, and an uncertain request is recovered by reading the same
IDs without retrying the mutation. Explicit deletion conflict choices either
trash the reviewed subtree or restore its current contents through normal
verified downloads; configured conflict policy does not select a side.

Full local formatting, lint (0 issues), offline/race suites, native build, and
Linux amd64 cross-build pass. The enabled macOS live suite passed in 313.614
seconds, including initial/incremental sync, revision pinning, upload recovery,
and deletion. After review fixes, focused live deletion acceptance passed in
49.349 seconds with exactly two Trash requests, independent root/descendant
verification, no-op repeat, and fixture cleanup. A prior verification read failed
after Trash and a retry failed while seeding; both retained fixture runs were
cleaned with the ownership-checked CLI. Direct reads confirmed inherited Trash
flags and showed metadata versions increase while content revision/time/hash
remain stable.

Independent static review found nested-journal validation, conflict/journal
coexistence, post-Trash fingerprint verification, and partial cloud restoration
issues. Regression tests reproduced the blockers and all findings are addressed.
Cloud restoration keeps profiles incomplete until downloads finish, preserves
unrelated tombstones, permits their explicit resolution during partial restore,
and resumes through download-only sync. PR #10 is open. Its first CodeRabbit
review found that unrelated local edits could strand cloud restoration and that
conflict filtering could mutate a planned sibling through a shared slice. Both
findings are fixed with regression coverage in commit `f377e79`. The suggestion
to retire an uncertain Trash journal when a read shows the item active is
declined: an in-flight request can still settle after that read, so clearing the
journal would permit an unsafe blind retry. The original mutation error is
available for diagnostics while the returned message remains sanitized. On
`f377e79`, local formatting, lint, full tests, race tests, native build, Linux
amd64 cross-build, Linux checks, CodeQL, and dependency review passed. CodeRabbit
was still marked “Review in progress” at 09:14 UTC, about five minutes after it
started; no completed review for that head was available. Next, inspect the
CodeRabbit summary, inline comments, and threads for the latest PR head, assess
any new findings, and address valid ones. Linux live runtime results are recorded
below; cross-build is compilation only.
Drive Trash is reversible, but its API has no conditional write; the spec records
the residual race between final preflight and the request. Local file watching
remains planned with daemon orchestration; one-shot sync rescans local state on
each invocation.

## Linux live acceptance, 2026-10-22

On Linux x86_64 at `8123f12`, the explicitly enabled `mise run test-live`
finished in 270.050 seconds with one failure. Configuration validation, local
deletion, incremental sync, current-head revision pinning, conditional-write
probing, and two-way upload/concurrent revision recovery passed. Initial sync
rejected a metadata-version change during download while identity, parents,
content size/hash, ownership, and active status still matched. This repeats the
previously recorded macOS symptom. Independent fixture inspection verified five
files and three directories, and ownership-checked cleanup succeeded.

A fresh focused `TestInitialSyncLive` retry passed in 38.686 seconds, including
verification, no-op repeat, and owned cleanup. Every live scenario has now passed
on Linux, but the aggregate run was not green; the intermittent initial-download
version check remains unresolved. Next, investigate why Drive advances metadata
version after fixture seeding and whether the download consistency check can use
a proven content identity without weakening change detection. Private records
remain outside Git; credentials, generated IDs, and synced contents were not
printed. The initial sandboxed attempt could not create private run directories
and failed temporary-path validation before Drive operations; rerunning with
the required filesystem/network access passed configuration validation.

## Download metadata-version reliability

Approved [spec 000008](spec/000008-download-metadata-version-design.md),
[decision 0007](decisions/0007-download-metadata-version-proposal.md), and the
paired [plan](implementation-plans/000008-download-metadata-version-plan.md)
are implemented natively on `fix/download-metadata-version`. One comparison now
validates transfer, initial-download recovery, and unpublished replacement
recovery. Higher numeric versions require unchanged revision/time, size/hash,
and file structure/access. Missing revision/time evidence retains the strict
version check. Planned journal snapshots remain intact, and subsequent scans
reconcile newer metadata without another transfer or destination-file rewrite.
Move, upload, and Trash preconditions retain their existing rules.

Regressions reproduced the transfer and recovery failures before the respective
fixes. Deterministic tests cover byte and metadata rejection, disk-reloaded
interruption phases, save faults, artifact preservation, legacy strict fallback,
HTTP reconciliation, and cloud restoration with an unrelated deletion tombstone.
Existing stale-content fixtures now change revision as well as version, so they
continue testing real changes alongside the new version-only acceptance cases.

Formatting, lint (0 issues), full offline/race suites, and the native Linux build
pass. The explicitly enabled full Linux live suite passed in 279.377 seconds:
configuration, deletion (46.65s), incremental sync (73.86s), initial sync
(38.32s), revision pinning (23.44s), conditional-write probing (32.16s), and
upload/concurrent revision recovery (64.94s). All scenarios completed their
fixture-owned cleanup. No credentials, generated IDs, or synced contents were
printed or committed. This is a passing aggregate run, unlike the earlier
failed run and focused retry recorded above. The cause of that original Drive
version increase remains unknown; deterministic cases establish the exception's
safety rule without attributing a cause.

Independent read-only review of `8123f12..1967fc8` found no critical, important,
or minor issues and no material test gaps; nothing was declined as outside
scope. The reviewer confirmed plan alignment and the recorded execution
choices. The user authorized opening a PR and rerunning tests with the dedicated
local token. [PR #13](https://github.com/torfstack/grove/pull/13) targets `main`.
Fresh lint, uncached offline/race suites, and the native Linux build pass. A full
local-token live rerun passed in 275.451 seconds with fixture-owned cleanup.
CI, CodeQL, and dependency review passed on `cf301cd`. At 19:46 UTC,
CodeRabbit still reported "Review in progress" for that head, nearly ten minutes
after starting at 19:37 UTC. Its summary named the correct commit and selected
all 19 changed files, but the reviews API, inline-comments API, and GraphQL
review threads contained no feedback. CodeRabbit's
[status page](https://status.coderabbit.ai/) reported degraded GitHub pull-request
performance; that does not establish the cause of this particular delay.

CodeRabbit subsequently completed its implementation review of
`8123f12..cf301cd` and reported no actionable comments, minimal merge risk,
and no architecture-level concerns. The complete summary was read through
GitHub, and the inline-comments API and GraphQL review threads were checked:
both contained no findings. Its retained comparison and recovery-safety
observations agree with the approved scope; no fixes or declined suggestions
remain from that review.

Documentation-only follow-ups record the fresh local-token acceptance and
review outcome. No Go code changed after the reviewed implementation. The PR
remains open for the user's integration decision; check the latest CI and
CodeRabbit status before merging.

## Minimal Linux daemon design

[PR #13](https://github.com/torfstack/grove/pull/13) merged into `main` at
`ccfa67e` on 2026-10-22. Its final checks passed; CodeRabbit found no actionable
implementation findings and skipped re-reviewing the documentation-only changes
as similar. The earlier PR-open narrative above records that session's state.

The user selected periodic background sync for one profile as the next feature
and chose a small config file over command-line settings. Approved
[spec 000009](spec/000009-linux-daemon-design.md) and
[decision 0008](decisions/0008-linux-daemon-proposal.md) are on
`feat/linux-daemon`. Agreed details include JSON config, an existing-profile
reference, explicit mode, a five-minute default interval, sequential scheduling,
safe signal cancellation, lifetime daemon exclusion, and offline status using
lock-observed ownership plus historical records. File watching and systemd
installation remain follow-ups. A fresh read-only builder check reported
"nothing important left"; self-review clarified startup guard-file ordering,
startup contention, and comparison against the original validated binding.
The paired [implementation plan](implementation-plans/000009-linux-daemon-plan.md)
is prepared for review with seven tasks covering leases, the locked existing-
profile API, config, scheduling, offline status, process lifecycle, and live
acceptance. Native execution is retained as the user's existing preference.
Next: review the plan before implementation. No Go code changed or tests ran
while preparing the spec and plan.

The user approved plan 000009 for native execution. Task 1 adds typed lock
contention and exclusive/shared-probe lifetime leases. Focused privatefs tests
and race tests pass, including a separate process and canonical parent aliases.
The remaining six tasks and full/local live verification are pending.

Task 2 adds locked existing-profile execution and offline inspection. Full
syncengine and race suites pass, including missing/rebound state rejection,
held-lock checks, incomplete download versus two-way validation, conflict
counts, uncertain upload preservation, and read-only Trash outcome recovery.
Normal one-shot execution shares the same engine body and remains covered.

Task 3 implements strict descriptor-validated Linux JSON configuration with
owner-only permissions, explicit modes, duration limits, duplicate/unknown-field
rejection, canonical profiles, and config/destination/reserved-record exclusion.
Focused config tests pass. Scheduling, status, binary/process, and live work
remain pending.

Task 4 implements the sequential loop, lifetime ownership, elapsed waits,
private advisory records, and safe cancellation/cleanup. Daemon/privatefs test
and race suites pass. Status cannot recreate a deleted profile: the shared
atomic writer now has an existing-parent-only entrypoint. Contradictory counts
before a recorded attempt completes are rejected by a reproduced regression.
Offline status, binary/process verification, and live acceptance remain pending.

Task 5 implements offline status and CLI wiring. Daemon, CLI, and command test
and race suites pass, covering stale records, invalid inspection, concurrent
readers, busy summaries, private-data redaction, partial errors, and faithful
operation counts. Status works without a token file or Drive access. Binary/
process acceptance and the dedicated-account live scenarios remain next.

Task 6 adds the foreground Linux binary and builds both commands. Real-process
acceptance passes SIGINT/SIGTERM during transfer and wait, forced-death restart,
profile aliases, manual sync/recovery exclusion, and shared-token contention.
Cancellation retains its identity through private Drive errors, including Go's
signal-specific cancellation cause. Formatting, lint (0 issues), full offline/
race suites, and both native builds pass. Live daemon acceptance remains next.

Task 7 adds gated actual-binary live download/upload scenarios and operator docs.
The first focused download passed in 76.96s. Upload independently verified Drive
bytes but its no-op snapshot preceded a later metadata reconciliation, changing
a directory mtime. The corrected test first establishes a zero-operation cycle;
focused upload then passed in 46.14s. The failed process was stopped and its
recorded owned fixture was subsequently cleaned with ownership checks. No
uncertain mutation was retried. No-op acceptance now checks all local file hashes
and file/directory mtimes across a subsequent cycle.

A shared-engine regression also proved cancellation could hide a cleanup failure;
close failures now join the original error through a sanitized message. Extended
Drive regressions preserve cancellation through folder/pin response decoding,
revision downloads, and upload initiation/transfer/completion. Focused tests pass.
The full enabled live aggregate and final independent review are pending.

The full enabled Linux live aggregate passed in 398.704s, including daemon
download (71.37s), daemon upload (46.57s), deletion, incremental/initial sync,
revision pinning, conditional-write probing, and upload/concurrent revision
recovery. Every scenario completed fixture-owned cleanup. The probe again showed
Drive accepting a stale version condition; existing documented race limits stand.

Independent read-only review of `ccfa67e..2040386` found one Important issue:
several shared engine and OAuth boundaries still discarded cancellation causes
above the fixed Drive client. No Critical/Minor findings or declined judgments
were reported; the reviewer accepted the plan and recorded implementation choices.
Regression tests reproduced cause loss in RunExisting uploads/file/folder creates,
upload staging and private-stage verification, conflict checks/downloads, Trash
descendant verification, and actual OAuth refresh. Fixed-message wrappers retain
those causes and genuine joined close failures while preserving uncertain intent,
verified stages, credentials, and no-blind-retry rules. A real SIGTERM subprocess
regression also covers a blocked folder creation with a retained create-intent.
Its fake HTTP handler initially hung on an unread request body; consuming that
body before blocking fixed the test server's cancellation detection. No production
endpoint or mutation behavior was changed for the test. Fresh full checks and a
second enabled live aggregate on the final fixes are pending.

## Minimal Linux daemon complete

All seven tasks of spec/plan 000009 are implemented on `feat/linux-daemon`.
The independent review's one Important finding is fixed with the regressions
listed above; no Critical, deferred Minor, or declined findings remain. The
single fix pass preserved cancellation causes throughout engine/authentication
boundaries and retains uncertain journals/stages without repeating mutations.

Final formatting, lint (0 issues), all 11 offline and race-tested packages, and
both native Linux builds pass on `e3b1d26`. The final explicitly enabled full
live suite passed in 410.947s using the dedicated local token: daemon download
76.08s, daemon upload 48.33s, deletion 47.49s, incremental 78.14s, initial 39.66s,
revision pinning 24.93s, conditional-write probe 33.59s, and upload/concurrent
revision recovery 62.71s. Every scenario completed fixture-owned cleanup. A
macOS arm64 cross-build passed before the final cancellation-only fixes; no
non-Linux daemon runtime acceptance is claimed. Credentials, generated IDs, and
synced contents were neither printed nor committed. README documents private
config, foreground lifecycle, historical status, modes, and operator actions.

The changes are committed locally; no PR, push, or merge has been requested for
this daemon branch. Next: choose integration, then a bounded systemd-user-service
or file-watching ticket. Runtime remains Linux-only, config changes require a
restart, and existing Drive conditional-write/revision-pin limitations remain.

Environment note: an early mise invocation reported removing older globally
installed Bun, Node, and Java versions. This was not requested; subsequent
commands used non-login shells and did not repeat it. Its cause was not
established. No unrelated repository changes were made.

## Linux daemon pull request

2026-10-24: the user authorized pushing `feat/linux-daemon` and opening a PR to
`main`. Fresh offline tests pass; the full offline/race/build/lint and dedicated-
token live results above remain the implementation verification. CI and
CodeRabbit review of the published branch are pending. Retrieve the summary,
inline comments, and review threads for the latest head before declaring ready;
fix valid findings and wait for fresh checks. Merging remains unauthorized.

[PR #15](https://github.com/torfstack/grove/pull/15) is open against `main`.
CodeRabbit explicitly skipped automatic review of `e852743`, stating that the
repository has fewer than 10 stars. Its successful status therefore does not
mean a review occurred. The summary was retrieved through GitHub; reviews,
inline comments, and GraphQL review threads are all empty. A manual review
trigger requires posting a PR comment, for which separate authorization is
required by this repository's feedback rules. Next: obtain that authorization,
trigger manual review, assess any findings, and verify the latest checks. CI
and CodeQL Go were still running during this inspection; dependency review
and CodeQL Actions passed. No merge is authorized.


2026-10-24: the user authorized the manual CodeRabbit trigger. The full review
of `ccfa67e..43e724b` completed at 12:17 UTC, selected all 56 changed files, and
reported low merge risk with no confirmed functional problems. Its three inline
findings are valid documentation corrections: remove local watching from current
daemon capabilities, replace unfinalized status/daemon command wording, and
advance this document's update date. All three are corrected, including adjacent
stale daemon-design/future-tense statements. No Go code changed. The complete
summary, submitted review, inline comments, and review threads were retrieved;
there are no additional findings to decline or defer. CI and security checks
passed on the reviewed head. Documentation validation passes; fresh CI and
CodeRabbit feedback for the documentation fix are the next check. The service
also reports that its one included review per hour has been consumed; verify
actual follow-up availability rather than treating a skipped check as review.

The three CodeRabbit documentation corrections are pushed in `3fc6d06`.
An authorized incremental review trigger was accepted, but the latest-head
summary then explicitly reported the hourly free OSS review limit: the next
included review is available around 13:10 UTC on 2026-10-24 (the bot reported
50 minutes remaining at approximately 12:20 UTC). This is a rate-limited skip,
not a completed re-review, despite its successful check status. The original
full review remains applicable to unchanged Go code; only documentation changed
after it. No new submitted review or additional findings have appeared. The
three original threads remain open; fixes are pushed, with no replies or thread
resolutions posted. Next: after the allowance resets, trigger an incremental
review on the current head, inspect its summary/comments/threads, and handle any
new findings. CI for the documentation follow-up is checked independently.
No merge is authorized.

A subsequent GitHub inspection of `20392df` reports all three original review
threads resolved; no thread-resolution API call or reply was made by this agent.
Linux CI, CodeQL Go/Actions, and dependency review all passed on that head. The
only submitted CodeRabbit review still covers `43e724b`; subsequent changes are
documentation-only. The latest automatic review is again skipped by the OSS
manual-trigger policy, and the attempted incremental review was explicitly
rate-limited as recorded above. No functional findings or unresolved actionable
comments remain; the remaining limitation is confirmation of the doc-only fixes
by a fresh manual review after the allowance resets.

2026-10-24: the user changed the workflow to one completed CodeRabbit review per
PR. [Decision 0009](decisions/0009-single-coderabbit-review.md) and AGENTS.md now
record this rule: assess and fix the initial findings, verify, and wait for CI;
do not request or wait for CodeRabbit re-review unless explicitly asked. This
supersedes the quota-reset/re-review next steps above. PR #15 has already received
its one full review; all three findings are fixed and its threads are resolved.
The user also requested a fresh actual-groved live test, so both dedicated-token
periodic download/upload scenarios are running. No merge is authorized.

The fresh user-requested actual-groved live run passed in 117.606s on 2026-10-24:
`TestDaemonPeriodicDownloadLive` 72.25s and `TestDaemonPeriodicUploadLive` 45.35s.
Both built and launched the actual binaries with private disposable profiles and
the dedicated test token, independently verified content and subsequent no-op
cycles, checked offline status and SIGTERM shutdown, and completed fixture-owned
cleanup. The download scenario also verified busy token exclusion during an
owned remote mutation. No credentials, generated remote IDs, or synced contents
were printed. No Go code changed. CI/security checks passed on `af062da`; this
follow-up records results only. Under decision 0009, no additional CodeRabbit
review is requested or awaited.

## Systemd user-service pull request

2026-10-24: the user authorized pushing `feat/systemd-user-service` and opening
[PR #16](https://github.com/torfstack/grove/pull/16) against `main`. Published
implementation head is `f5c2f42`. The initial push was rejected by automatic
approval review as private/unverified egress; read-only checks established that
origin exactly matched the recorded `git@github.com:torfstack/grove.git` and
GitHub reported the repository public. The reviewed retry succeeded.

CodeRabbit skipped automatic review because the repository has fewer than ten
stars. The user explicitly authorized the manual `@coderabbitai review` comment,
which was posted. The initial full review completed at 13:47 UTC on `f5c2f42`,
selected all 11 changed files, and reported low merge risk with one actionable
Minor finding. The completed summary, submitted review, inline comment, and
all review threads were retrieved; no additional findings appeared.

The finding is valid: the guide's unit-path check used systemd-analyze's local
path list instead of the running manager's UnitPath. It now recommends
`systemctl --user show -p UnitPath --value`, requires the shell-derived install
directory to match a reported path, and explains rechecking newly created
directories after daemon-reload. The actual command was verified with matching
and deliberately mismatched shell XDG_CONFIG_HOME; installed systemd docs confirm
the distinction. No unit or Go behavior changed. Documentation checks pass.
Linux CI, dependency review, and CodeQL Go/Actions passed on the reviewed head;
fresh Linux CI, dependency review, and CodeQL Go/Actions all passed on the
documentation fix `a5c7d03`. The original thread is now outdated but remains open;
no reply or manual thread-resolution action was posted. All actionable findings
are addressed. Per decision 0009, no second CodeRabbit review is requested or
awaited. This follow-up records results only. No merge is authorized.

Local watching Task 1: strict optional watch_local configuration and offline
historical status are implemented; daemon/CLI tests pass. Baseline full offline
tests passed with filesystem/loopback access and a temporary Go cache. Watching
runtime is not connected yet.

Task 2 adds deterministic debounce/periodic/retry scheduling. Scheduler tests
and daemon race tests pass. Selectable timers extend the existing clock contract
rather than replacing periodic-only test injection.

Task 3 implements recursive descriptor-anchored Linux inotify watching using
existing x/sys. Native and daemon race tests pass, including overflow repair,
repeated directory replacement, symlink exclusion, root identity, and reader
shutdown. Registration requires /proc/self/fd. Event hints never resolve paths
for engine operations; full engine scans remain authoritative.

Task 4 connects watch hints to one sequential shared-engine worker while the
scheduler continues draining events. Daemon/CLI/process race tests pass, covering
completion-boundary edits, retry limits, historical deadlines, cancellation,
watcher errors, and cleanup-before-lease-release ordering. Periodic-only behavior
retains its original wait path and shares attempt classification.

Task 5 real subprocess acceptance passes, including three repeated race-enabled
runs: Grove's own downloads settle after one no-op follow-up, an edit during a
blocked transfer is observed, SIGINT/SIGTERM clean up, root replacement stops
visibly, and lifetime ownership is released. A reproduced transient-probe
ENOENT during watcher enumeration now triggers coverage repair; deterministic
and actual-directory-to-symlink swap regressions pass. No shared engine mutation
semantics changed.

Task 6 adds gated actual-binary watch-triggered upload acceptance and operator
records. Disabled-mode acceptance reports an explicit SKIP without token/network
use; authenticated local watching remains untested. Fresh fmt, lint (0 issues),
all 11 offline/race packages, both Linux builds, and diff checks pass. Both
binaries also cross-build for macOS arm64; no non-Linux runtime is claimed.
The independent whole-change review and hosted PR review/checks are next.

Independent whole-change review of `23c583b..dc8cb58` found two Important
shutdown-ordering defects and no Critical findings. Deterministic regressions
reproduced both: SIGTERM masked queued/late watcher failures, and cancellation
during reconciliation became fatal while genuine completion cleanup errors
could be lost. The single fix pass preserves sticky reader errors after join,
suppresses only expected closed-reader cancellation, and distinguishes graceful
repair cancellation from genuine engine/repair faults. All five new shutdown/
read-error regressions pass. Fresh fmt, lint (0 issues), full offline/race suites,
both Linux builds, both macOS arm64 cross-builds, and diff checks pass on the fixes.
The reviewer also identified an overstated verification sentence: the plan now
explicitly records that directory churn does not forcibly inject kernel watch-
descriptor reuse/stale-event ordering. Authenticated watching remains gated/unrun;
network filesystems, non-Linux runtime, and adversarial transient reparenting
are not claimed. Event hints never become mutation paths or deletion authority.
The user authorized PR publication, completed CodeRabbit review, fixes, passing
CI, and merge; publication and hosted review/checks are next.

## Local watching PR and dependency maintenance

[PR #17](https://github.com/torfstack/grove/pull/17) is published. Linux CI,
CodeQL Go/Actions, and dependency review passed on implementation head `9fb0c84`.
CodeRabbit skipped automatic review for the repository's star count; the manual
request at 14:28 UTC was rate-limited. The retry at 17:09 UTC was accepted and
completed its initial full review of `23c583b..9fb0c84` at 17:16 UTC. A successful skipped
status is not review evidence; retrieve the completed summary, inline comments,
and review threads before merging. The user has authorized that workflow and
merge after fixes and fresh CI; no second completed review is required.

The next bounded maintenance work is completed: PR #11 merged at `002a20e`
(x/sys v0.49.0) and PR #14 at `750ba2a` (immutable mise/CodeQL action updates).
Their completed CodeRabbit summaries were retrieved and assessed: PR #11 reviewed
`1d5f7ded` with unchanged go.mod/go.sum in the later pre-update head; PR #14
reviewed `c974994`. Both selected the changed reviewable source files and reported
no actionable findings. Submitted reviews, inline-comment APIs, and GraphQL
review threads were retrieved and empty; comment-based completed summaries,
not successful status checks, establish the reviews. No re-review was requested.
Both branches were refreshed against main, all hosted CI/security checks passed,
and each merge used the verified head. Upstream release tags resolve to the
pinned action commits, with CodeQL init/analyze aligned.

Combined local validation of the dependency updates with watching passes module
verification, fmt, lint, full offline/race suites, both Linux builds, and macOS
arm64 cross-builds. The watcher branch now includes both dependency merges.
A further regression reproduced attempt-local timeout/cancellation being labelled
as daemon cancellation after attempt-classification extraction; classification
now requires an actual daemon cancellation cause. The regression, daemon race
suite, and fresh full integrated fmt/lint/offline/race/build checks pass.
This regression-backed fix follows the completed initial CodeRabbit review;
push and fresh CI are next.
Authenticated watching remains gated and unrun.

PR #17's initial full CodeRabbit review completed at 17:16 UTC on `9fb0c84`,
selected all 31 changed files, and reported minimal merge risk with no actionable
findings. The entire summary, submitted-review API, inline comments, and GraphQL
review threads were retrieved; the latter three are empty. There are no findings
to decline or defer. The initial review covers the implementation; the narrow
attempt-timeout classification regression/fix and already-reviewed dependency
merges follow it. Full integrated local checks pass. Per decision 0009, no second
CodeRabbit review is requested or awaited. Push and fresh integrated-head CI are
next, then merge under the user's standing authorization.

The primary checkout is now clean on main with both dependency merges. Its
pre-implementation design-only drafts were preserved in the named Git stash
`preserve local watching design drafts before implementation integration`;
those approved files are also committed on the watcher branch. The implementation
worktree remains `/tmp/grove-local-watching` until integration completes.

All hosted CI/security checks passed on `7237fbb`, after the completed initial
review. A final deterministic regression then reproduced a remaining native
coverage-worker ordering: a genuine repair error returned concurrently with
cancellation was discarded. The worker now suppresses cancellation-only errors
and retains genuine faults for the scheduler's post-join drain. The failing
`TestWatchRepairFailureDuringCancellation` passes with the fix. Fresh fmt, lint
(0 issues), full offline/race suites, both Linux builds, both macOS arm64 cross-
builds, and diff checks pass. This narrow shutdown fix is pushed for fresh CI;
no additional CodeRabbit review is requested under decision 0009.

Remote detection Task 1 implements strict optional remote_poll_interval and
historical interval/check timestamp/outcome fields. Existing disabled behavior
remains valid; enabled intervals must be at least ten seconds. Daemon/CLI normal
and race coverage passes. Remote polling execution is not connected yet.

Remote detection Task 2 adds the separate bounded changes HTTP interface, opaque
cursor encoding, scoped My Drive queries and checked response cleanup. Drive
normal/race tests pass. The response-cap regression also fails when the 1 MiB
cap is deliberately weakened, then passes with the cap restored. No Drive IDs
or response bodies are exposed by the new boundary.

Remote detection Task 3 adds locked read-only feed checks, original-binding
comparison, complete pagination and cursor preservation on partial/error results.
Sync-engine normal/race tests pass, including real fake-HTTP pagination, missing/
rebound/busy profiles, unchanged state bytes and genuine close failures joined
with cancellation. A typed cleanup fault lets the daemon stop rather than hide
resource failures as ordinary remote-check errors.

Remote detection Task 4 implements the bounded polling source and a cancellation-
aware job gate. Daemon race tests pass for immediate initialization, check budget,
cursor retention, partial dirty hints, failed/busy retries, drained observations,
and sticky cleanup faults preserved after source join. Native watcher tests remain
green; remote execution integration is next.

Remote detection Task 5 integrates optional local/remote sources with one existing
scheduler and serialized API gate. Affected daemon/CLI/process race suites pass.
Real daemon processes detect fake remote edits before a ten-minute periodic
interval, then empty checks preserve the prior attempt timestamp/counts. Remote-
only, combined-source and in-flight-check SIGTERM cases release lifetime ownership.
Remote observations persist only across valid record phases and do not erase
normal sync history. Live remote detection and final review remain next.
