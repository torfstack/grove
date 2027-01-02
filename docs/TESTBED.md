# Drive testbed

The agreed approach is a dedicated disposable Google account plus a versioned
fixture manifest. The baseline workflow is merged into main and passed live acceptance on macOS.
The incremental scenario is implemented on `feat/incremental-download`; dedicated-
account live acceptance passed on macOS on 2026-10-10.

On Linux x86_64 on 2026-10-22 at `8123f12`, the full live suite completed in
270.050 seconds with one initial-sync failure: Drive's metadata version changed
during download while identity, parents, size/hash, ownership, and active status
still matched. All other live scenarios passed, including deletion, incremental
sync, revision pinning, conditional-write probing, and upload/concurrent revision
recovery. The retained fixture passed independent inspection and owned cleanup.
A fresh initial-sync retry passed in 38.686 seconds and cleaned its fixture.
Linux execution is now demonstrated for every live scenario, but the aggregate
suite is not fully green; the intermittent initial-download consistency check
remains unresolved.

The metadata-version fix from spec 000008 subsequently passed the full Linux
live suite on 2026-10-22 in 279.377 seconds. Initial sync, incremental sync,
revision pinning, stale-write probing, two-way upload/concurrent revision
recovery, and local deletion all passed with fixture-owned cleanup. Formatting,
lint, full offline/race tests, and the native Linux build also passed. The
version-only failure is covered deterministically for transfers and disk-reloaded
recovery; the original server-side trigger remains unknown. A subsequent fresh
full-suite run for PR #13 using the dedicated local token also passed in
275.451 seconds with fixture-owned cleanup. Uncached offline/race tests, lint,
and the native Linux build passed again before PR review.

## Google setup (user)

1. Create a Google account holding only disposable test data.
2. Create a Cloud project and enable the Google Drive API.
3. Configure OAuth as External / Testing and add that account as a test user.
4. Create a Desktop app OAuth client for the initial Linux target and download
   its JSON credentials. Store them outside Git.

Use browser-based user OAuth, with a locally stored refresh token. The account
password is never required by Grove or the assistant. Implement a desktop
loopback authorization flow; the quickstart's sample authentication code is not
the specification for our production flow.

Read-only initial download tests can use `drive.readonly`; two-way operations
need `drive`. `drive.file` does not grant access to arbitrary existing content.
OAuth scopes cannot restrict the full Drive scope to our fixture folder; that
boundary must be enforced by the test harness. External / Testing refresh tokens
using Drive scopes expire after seven days, so reauthentication is expected.

Sources: [Go quickstart](https://developers.google.com/workspace/drive/api/quickstart/go),
[Drive scopes](https://developers.google.com/workspace/drive/api/guides/api-specific-auth),
[token expiration](https://developers.google.com/identity/protocols/oauth2#expiration).

## Repeatable fixtures

Commit a manifest with logical entry IDs, parent relationships, Drive names,
entry types, deterministic content, and content hashes. Use relationships rather
than paths as identity because Drive permits duplicate sibling names.

Each seed run creates a fresh remote root and a local run record mapping logical
IDs to actual Drive IDs. Generated IDs, tokens, and run state stay outside Git.
Local downloads use a fresh temporary directory and a dedicated Grove profile.

Start with a portable baseline: nested and empty folders, zero-byte files, text,
binary content, and Unicode names. Verify membership, sizes, and content hashes;
do not require identical timestamps. Run sync twice and verify the second pass
does no unnecessary work.

Keep duplicate sibling names in a separate edge-case fixture until name mapping
is specified. Later add incompatible names, shortcuts, Google-native documents,
sharing, remote changes, and concurrent edits with explicit expected outcomes.

Seeding, inspection, verification, and cleanup are separate operations. Cleanup
targets only objects recorded as belonging to that run; it must never search by
folder name alone or clear the account wholesale. Failed runs retain diagnostic
records without credentials for investigation.

## Test layers

- Fast offline tests cover manifest validation, planner decisions, simulated
  network failures, and recovery behavior.
- Live tests are explicitly enabled, exercise the real Drive API, and verify
  fixtures using expected content rather than the sync engine's own conclusions.
- Live tests are not part of the default offline test suite. Public CI receives
  no test account credentials by default.

### Test commands

Run `mise run <task>` from the repository root. See [mise.toml](../mise.toml)
for tool versions and command definitions.

| Task | Coverage |
| --- | --- |
| `test` | Default Go tests with live gates off |
| `test-race` | Go tests with the race detector |
| `coverage`, `coverage-desktop` | [Offline and separate tagged statement coverage](CODING.md#coverage-and-maintainability) |
| `metrics`, `metrics-desktop` | Production Go limits and engine import paths, advisory structure and test diagnostics |
| `test-ci` | Coverage reporting, metric comparisons and [Git path and workflow job selection](decisions/0039-workflow-tests.md) |
| `bench` | [Offline sync performance](#offline-sync-benchmarks) |
| `test-desktop` | [Linux desktop Go tests with native Wails dependencies](#configured-desktop-sign-in) |
| `test-macos-acceptance` | [Mac Companion with disposable profiles and simulated Drive](#apple-silicon-companion-acceptance) |
| `test-ui` | [Headless Chromium at 420, 460 and 760 pixels](#desktop-navigation) |
| `test-systemd` | [Disposable unit on the real Linux user manager](#linux-desktop-setup-acceptance) |
| `test-reliability` | [Sustained sync, outages and daemon recovery](#sustained-linux-sync) |
| `test-login` | [Two console logins in Debian with Docker](#sustained-linux-sync) |
| `test-packages` | [Native Linux install and upgrade in Docker](#native-linux-packages) |
| `test-packaged-ui` | [Two-way desktop controls in a Debian VM](#packaged-two-way-desktop) |
| `test-login-reboot` | [Graphical startup and reboot in a disposable VM](#graphical-login-and-reboot) |
| `test-live` | [Dedicated-account Drive acceptance](#completion-criteria-for-the-first-testbed-implementation) |
| `test-live-performance` | [Dedicated-account Drive measurements with both live gates](#live-drive-performance) |

Run these tasks individually. The shortcuts add no work to default tests or CI.

## Completion criteria for the first testbed implementation

Authenticate as the test account, seed the baseline fixture, download it to an
empty local directory, verify expected content, and repeat the sync without
unnecessary transfers. Record failures and preserve enough run state to inspect
them. Command syntax and private records are defined in
[spec 000002](spec/000002-initial-sync-design.md) and implemented by the paired plan.

Run `mise run test-live` with `GROVE_LIVE_TEST=1`, an absolute dedicated
`GROVE_TEST_TOKEN_FILE`, and an absolute `GROVE_TEST_RUNS_DIR` outside Git. The
suite uses page size 2, seeds a new root, independently verifies content, checks
zero second-run media requests and unchanged local mtimes, then cleans up on
success. Failed runs retain their private records and remote data. Offline tests
cover interruption/recovery and use a local HTTP Drive server for the full CLI
workflow. Public CI does not receive credentials. See README for executable setup.

`TestConditionalUploadConflictLive` probes Drive's stale-write behavior using
fixture-owned content. On 2026-10-10 it found no HTTP ETag in the Drive v3
metadata response. A matching-version resumable update succeeded, but a second
update using that now-stale version in `If-Match` also returned HTTP 200 and
replaced the competing content. The test independently verified the change,
restored the competing bytes, and cleaned up the fixture. A server-enforced
condition is unavailable, so existing-file uploads use the approved
preflight-and-revision-recovery design documented below.

A fixture-owned live spike uploaded stale content after a competing edit, found
the competing bytes in Drive's revision list, marked that revision `keepForever`,
and downloaded it for independent verification. A focused live test also
confirmed that the current head can be pinned and unpinned before an update.
End-to-end upload acceptance passed: Grove uploaded a local edit, uploaded a
later local edit, recovered a remote write injected during an upload, verified
the captured revision bytes, and resolved the conflict by installing and
uploading the cloud candidate.

After PR review fixes on 2026-10-11, initial sync, incremental sync, current-head
pinning, and upload/conflict recovery passed again. The aggregate live suite
failed in the separate conditional-write probe's metadata read. A standalone
probe retry reached cleanup but encountered a transport error; retained fixtures
were cleaned successfully through the ownership-checked CLI. The aggregate live
command is not fully green.

On macOS on 2026-10-12, a fresh full-suite run passed incremental sync,
current-head pinning, conditional-write probing, and two-way upload/concurrent
revision recovery. Initial sync failed its post-download consistency check:
Drive returned the same file identity, parents, content, ownership, and trash
state, but a different metadata version. The failed fixture was cleaned with
the ownership-checked CLI. The conditional-write probe again showed that Drive
accepted a stale version condition with HTTP 200; the probe restored the
competing content and cleaned its fixture. Initial-sync live verification
remains unresolved.

The live run found that the initial revisions request must omit an empty
`pageToken`, and Drive rejects unpinning a revision after it becomes non-head
(`illegalKeepForeverModification`). Therefore successful updates and recovered
conflict revisions keep their pins. Drive allows at most 200 pinned revisions per
file, so repeated uploads consume that quota and further uploads stop safely when
it is full. Pin operations may also increment metadata `version` without changing
the head content revision; Grove treats that version-only change as unchanged
when revision ID, modified time, size, MD5, identity, and path match. Multiple
possible racing revisions remain journaled for manual recovery.

## Incremental acceptance

`testdata/fixtures/baseline/incremental.json` retains logical identities while
renaming a folder, renaming/updating a file, moving a file into a descendant
folder, and adding a folder/file. Payloads reuse committed baseline bytes.
The fake-HTTP CLI workflow applies these changes through owned fixture tooling,
inspects remote content, syncs, independently verifies the target manifest,
repeats without media transfers, and cleans up child-first.

`TestIncrementalSyncLive` runs the same scenario under existing live gates and
private run/session locks. Failed mutation records retain intent; inspect can
reconcile confirmed owned updates, and cleanup checks actual recorded parents.
Neither default tests nor public CI load live credentials. The incremental live
scenario passed on macOS on 2026-10-10 in 83.43 seconds; initial live acceptance
also passed in 41.06 seconds. Both runs completed owned remote cleanup.
Crash recovery is tested deterministically
with real local files and journal-save faults; kernel fsync failure is not
independently injected at every transition. Linux runtime evidence comes from
Linux execution/CI, not the cross-build.

## Daemon acceptance on Linux

The opt-in live suite includes `TestDaemonPeriodicDownloadLive` and
`TestDaemonPeriodicUploadLive`. Each passes the dedicated-token gate before
building actual binaries, seeds its own fixture, initializes a disposable profile,
and runs `groved` in the foreground with an isolated destination registry.
Download acceptance coordinates a fixture mutation through the same token lease
and observes a busy daemon attempt. Upload acceptance independently reads Drive
bytes after a local edit. Both verify a later no-op cycle, unchanged local mtimes,
offline command status, SIGTERM exit, inactive ownership, and owned cleanup.
Bounded token-acquisition retries stop once fixture work begins; uncertain
mutations are never retried. Failed runs retain private process/status/fixture
records. Stop the process before inspecting or cleaning its recorded fixture.

Offline process tests use a test-only fake HTTP Drive with real token/profile/
destination leases. They exercise active and idle signal cancellation, a second
owner through an alias, manual sync/recovery contention, shared-token profiles,
forced process death, and restart recovery. Production has no fake endpoint flag.

## Systemd user-service acceptance

Spec 000010 acceptance ran on Linux with systemd 262.1 on 2026-10-24.
`mise run build` and the complete offline `mise run test` passed. Sandbox-only
attempts could not create Go cache entries, inspect some filesystem paths, or
open loopback listeners; the successful offline run used a temporary Go cache
and approved execution outside the sandbox. No Go code changed.

`systemd-analyze --user verify contrib/systemd/groved@.service` reported only
the expected absent `/usr/bin/groved` on this source-build machine. Validation
of a temporary copy of the template with a real executable override passed
without diagnostics. The copied template retained its shipped lifecycle options.

Isolated, uniquely named runtime-only user units exercised a harmless Python
helper. Manager properties confirmed Type=exec, Restart=no, SIGTERM,
KillMode=control-group, unlimited stop timeout, umask 0077, and journal output.
Actual argv checks verified home/config expansion, executable and config paths
with spaces, and a literal escaped instance containing `\\x2f` without converting
it to a directory separator. A journal marker was observed. A delayed SIGTERM
handler completed before clean service inactivity; a deliberate helper failure
remained failed with zero automatic restarts.

A separate runtime unit launched the built actual `groved` against a private
disposable `{}` config. It exited 1, reported the fixed invalid-version error in
the journal, and stayed failed with zero automatic restarts. Validation stopped
before profile, token, or network access. Every test-owned unit, runtime link,
drop-in, and disposable state directory was removed; no unit was enabled and
lingering was not changed.

The exact source-install shell block ran in a temporary synthetic home containing
spaces. The JSON was mode 0600; a second run refused existing files and preserved
all file hashes. Existing real-daemon tests passed with `-count=1`:
`TestGrovedProcessOwnershipAndSignals`, `TestGrovedProcessesShareToken`, and
`TestGrovedSignalDuringFolderCreation`. These use fake HTTP and actual process
signals/locks. Helper tests establish manager mechanics, not real sync;
authenticated daemon sync under systemd was tested separately below. Logout,
boot, and linger behavior remain untested. Existing opt-in foreground live
acceptance remains separate.

`TestDaemonSystemdDownloadLive` adds a separately gated systemd acceptance. Run
it with `GROVE_SYSTEMD_LIVE_TEST=1` in addition to the standard live-test gate,
dedicated token, and private runs path. It requires a running user manager whose
unit search path includes `~/.config/systemd/user`. The test uses a unique
instance, creates a source template there only when absent, and writes only its
own per-instance override and private config. It never enables the unit or
changes lingering. After the test it stops the unit and removes only paths it
created.

Authenticated service acceptance passed three times on 2026-10-25 (67.74s,
67.51s, and 67.02s), then three times on the PR branch on 2026-10-26 (67.77s,
68.06s, and 71.14s). Each run
built actual Grove binaries and initialized a disposable profile,
started `groved` through the user service template, applied an owned remote
fixture change, independently verified the download, observed a no-op cycle,
checked offline status while active and inactive, and stopped the service
gracefully. The test-only drop-in sets a 15-second stop bound and asserts that
the running manager loaded it. Fixture-owned remote data was cleaned by the test; its private local
run directory was removed after each successful run. Tokens and generated IDs
were not printed.

The independent review found a valid custom-XDG_CONFIG_HOME installation issue:
the original guide copied units to ~/.config/systemd/user even when that path
was absent from the manager's search path. An executable guide-block check
reproduced the missing unit under a custom config home before the fix. The guide
now uses `${XDG_CONFIG_HOME:-$HOME/.config}/systemd/user` consistently for units
and overrides, while keeping Grove JSON at the approved fixed home-relative
path. Default and custom config-home setup/repeat checks both pass after the
fix, including spaces in both paths. The shell and user-manager XDG environment
must agree. PR #16's completed CodeRabbit review identified that the inspection
must query the running manager, rather than systemd-analyze's local path list.
The guide now uses `systemctl --user show -p UnitPath --value` and requires the
shell-derived unit directory to match a reported path. The command succeeded
both normally and with a shell-only custom XDG_CONFIG_HOME, reporting the same
running-manager paths; installed systemd-analyze documentation confirms this
distinction. New directories require daemon-reload before rechecking.

## Local watching acceptance

Spec 000011 adds strict watch_local config and historical status. Deterministic
clock tests cover debounce, five-second cap, periodic fairness, busy/failure retry
limits, completion-boundary edits and historical deadlines. Native Linux tests
cover nested/atomic saves, moved-in directories, metadata/removal hints, read-only
silence, actual directory-to-symlink replacement, root identity loss, injected
overflow, descriptor churn, transient enumeration loss, bounded hints and cleanup.

Actual daemon subprocesses with fake Drive verify downloaded changes settle
after a no-op follow-up, edits during blocked transfers survive and are observed,
SIGINT/SIGTERM cancellation, fatal root replacement, and released lifetime locks.
Repeated race-enabled watcher process tests pass. A real transient validation-
probe directory disappearing during enumeration reproduced a coverage failure;
a deterministic retry regression and the process scenario now pass.

`TestDaemonLocalWatchUploadLive` is added behind the existing explicit dedicated-
account gates. It runs actual binaries with watch_local=true and a ten-minute
interval, observes local-edit upload before a 90-second observation timeout,
independently verifies Drive content, requests metadata-triggered no-op cycles,
checks stable content/mtimes and offline status, and cleans fixture-owned data.
Actual dedicated-account acceptance passed on 2026-10-25 in 42.888s; the upload
was independently verified in 7.50s. The first run exposed a harness race that
waited for transient upload counters; a following no-op could replace them.
The corrected test requires a completed post-edit attempt and independent Drive
bytes. Both runs finished fixture-owned cleanup, with no pending uncertain write.
No-op stability, offline status and SIGTERM shutdown passed. Native watcher evidence is local Linux filesystem
coverage, not a guarantee for network filesystems or authenticated systemd sync.


## Remote changes acceptance

Spec 000012 adds opt-in My Drive changes-feed hints without replacing complete
periodic scans. Fake HTTP and locked-service tests cover opaque cursor handling,
full pagination, partial/error retention, bounds, cancellation and cleanup.
Deterministic daemon tests cover initialization after startup, check/sync gate
serialization, busy/failed retries, valid historical record transitions and late
faults during shutdown. Real processes cover remote-only detection before a
10-minute periodic deadline, idle checks preserving prior attempt counts, combined
sources, signal cancellation during a check and lifetime lease release.

Dedicated-account actual-binary acceptance passed on 2026-10-25: remote download
73.73s, independently verified 12.40s after owned remote mutation completion;
watcher regression 41.96s, independently verified upload in 7.30s. Combined run
115.697s. Remote mode waits for post-cursor startup reconciliation and no pending
debounce before mutation, excluding startup work as the download trigger. Both
scenarios verify no-op content/mtime stability, offline configuration/status,
SIGTERM and owned cleanup. Remote live mode enables local watching to request
later no-op cycles; remote-only behavior has separate process evidence. Network
filesystem guarantees and authenticated systemd boot/logout remain unclaimed.


The shared helper's periodic regressions also passed after the changes: download
68.34s and upload 42.30s, combined 110.647s. Both verified content, no-op cycles,
status, shutdown and owned cleanup. All four daemon live scenarios therefore have
fresh dedicated-account evidence; no unrelated live engine aggregate was rerun.
Full pinned offline/race/lint/build checks and both macOS arm64 cross-builds pass.

Final review-fix acceptance passed in 161.388s: remote 74.74s (independent
download 12.70s), periodic upload 43.13s, watcher upload 43.51s (independent
upload 7.96s). This exercises the corrected post-write observation boundary and
cleanup cancellation ordering. A deterministic remote-only/combined regression
reproduced queued engine entry after failed remote cleanup, then passed with
synchronous lifetime cancellation while the shared gate is held.


## Linux desktop tray acceptance

For [GROV-145](decisions/0058-transfer-icons.md), run `mise run test-ui` for
normal and reduced-motion headers and `mise run test-wayland` for the
`org.grove.Desktop` Wayland app ID. Package layout checks compare the
installed launcher and all fourteen named SVGs against their source files.
The offline tray tests exercise icon signals and embedded sizes. To check
the macOS mask conversion alone on Linux, run
`go test internal/tray/icons_darwin.go internal/tray/icons_darwin_test.go`.
Native menu bar rendering requires macOS.

Spec/plan 000014 implements the separate Linux `grove-tray` companion. Offline
protocol tests require `dbus-daemon`; they create private buses and test actual
D-Bus replies/signals, watcher replacement, root/menu layouts, disabled actions,
configuration matching, asynchronous service jobs, and coordinator shutdown.
Actual-binary tests use disposable populated profiles with absent synthetic token
paths and a fake-provider daemon helper; production gains no endpoint override.

```sh
go test ./internal/tray ./cmd/grove-tray
go test -race ./internal/tray ./cmd/grove-tray
```

On 2026-10-27 `TestTrayProcessLifecycle` passed in 0.39s and
`TestTrayProcessDaemon` in 2.34s. They verify stopped/waiting/syncing transitions,
duplicate rejection, watcher replacement, Refresh/Quit, SIGTERM, unchanged profile
state and preserved daemon ownership after tray exit. Required full offline/race
suites and pinned lint (0 issues) also pass; all three Linux binaries and both
existing Darwin arm64 cross-builds pass. No live Drive tests were enabled.

Actual desktop acceptance used Sway 1.12's headless/pixman backend, a private
runtime directory/session bus, Waybar 0.15.0 with only its tray module, a
disposable profile and the fake-provider daemon helper. A virtual pointer in
that isolated compositor exercised hover and right-click. Screenshots were
inspected for the stopped icon, plain status tooltip, rendered menu, waiting and
syncing icons, and re-registration after Waybar restart. The named icons were
not installed, exercising embedded pixmap fallback. Quitting the tray left the
daemon running; the helper stopped gracefully afterward. A real Waybar root-menu
property warning was reproduced by a regression and fixed before the fresh
warning-free run. The ordinary compositor/bar and its configuration were untouched.

The production systemd adapter was separately exercised against the actual user
manager through its normal session bus, without publishing an item to the normal
panel. A unique `groved@tray-acceptance-…` runtime unit directly launched a
fake-provider harness named `groved` with a private matching config. Observe
validated the effective command/config; explicit Start reached active lease
ownership; explicit Stop reached inactive ownership. The unique unit/config,
fixture and runtime artifacts were removed; no service was enabled and lingering
was unchanged. The 15s timeout on that disposable harness was a test cleanup
bound, not a tray-imposed daemon stop deadline.

To repeat desktop acceptance, use an isolated compositor/session bus and
explicit disposable profile, enable only the panel's tray module, launch the
actual companion, and exercise tooltip/menu, record/lease transitions, bar
restart and tray quit. Use only fixture-owned state. For manager acceptance,
reserve a unique runtime instance and verify/remove only its unit and artifacts.
Do not rewrite normal services or session configuration as a verification step.

No independent second SNI host is installed in this environment. Protocol tests
are not a substitute for desktop acceptance: broader host compatibility remains
unverified. The next gate is the same icon/menu/tooltip/restart/quit checklist in
an independent host such as KDE Plasma or another panel. Desktop-entry autostart
has static validation and documented quoting; actual login/autostart is untested.


Independent whole-change review at `ac1ec50` produced four Important findings;
`TestTrayStartupBusyHistory`, `TestServiceDelayedFailureResult`,
`TestTrayStartupControlCancellation`, and `TestServiceStopUnavailableProfile`
all failed before their production fixes, then passed. A job disappearing before
its completion signal now shows an explicit unknown outcome and retains its job
identity so a delayed failure remains visible. A further fresh stable observation
can restore control eligibility without clearing that historical warning.
Fresh formatting/lint/full offline/full race/build/module checks pass after the
fixes. The actual user-manager adapter acceptance also passed again afterward.
The rebuilt final binary also passed the isolated pointer-driven Waybar checklist
again after review fixes, with no menu/property warnings; its owned temporary
profile/session artifacts were removed.

## macOS desktop integration

PR #25 builds on foreground-daemon PR #23. Linux and macOS CI passed on `5ae859d`: format/lint, full offline and race tests, rendered plist validation, native app build and Linux amd64 CLI/daemon cross-builds. The first macOS run found three temporary-path fixture failures; those and an independent fixture-overwrite issue were fixed after the initial CodeRabbit review of `73a6957`. No second review was requested. Interactive menu appearance and login behavior remain unverified. The unique-label launchd fixture uses a sleep process and a test-owned lease; it checks controller plumbing, not actual `groved` ownership or graceful daemon shutdown under launchd. Foreground daemon process tests separately cover ownership and shutdown. No live Drive test was run for this slice.


## Linux desktop setup acceptance

The default offline suite includes synthetic folder discovery and selective
scope, preservation after rejected setup, service errors and safe retry, and
existing-unit validation. Build the Wails command with `mise run build-desktop`.

Run the explicitly enabled disposable user-manager check from a Linux session
with a working systemd user manager.

```sh
mise run test-systemd
```

This installs a uniquely named fixture unit, exercises both login settings,
checks the process and profile lease, observes two completed sync attempts
against a synthetic provider, replaces the running daemon and checks that
a new session syncs with the saved schedule. It then removes the unit and its enablement link.
It uses the daemon runtime with a shortened fixture timer.

For authenticated UI acceptance, explicitly enable dedicated-account testing.
Use a disposable config and destination and fixture-owned remote data. Verify
the Google browser flow, choose a subset and confirm only that subset appears
locally. Close the window, confirm another attempt, and reopen to verify status.
Exercise both login settings and remove the test service, its enablement link
and the fixture data when done.

### Packaged Linux desktop acceptance on 2026-12-28

[GROV-27](https://torfstack.atlassian.net/browse/GROV-27) exercised the
Arch package from `9b3b17e` with the dedicated Drive test account. This
was a manual run through the packaged Wails window under Xvfb, the
session's browser and folder portal, and the real systemd user manager.

1. Build with `mise exec -- bash contrib/linux/package.sh arch 0.0.0`.
   Extract into a fresh private directory and keep the sibling commands
   together. Set `GROVE_GOOGLE_CLIENT_FILE` to the dedicated desktop
   client outside Git. Keep credentials out of the package.
2. Use an unused account slot and disposable XDG paths. Check the user
   manager's `UnitPath` and the slot's unit, config and state before
   starting. Stop if anything is already bound to that slot. Here
   account 1 was active, so we used `--account 2` and the manager's
   runtime unit directory with `XDG_CONFIG_HOME=$XDG_RUNTIME_DIR`.
   Use a private state directory and empty destination outside Git.
3. Give both baseline manifests the same unique fixture root name in a
   private copy. Seed with the dedicated write grant. Choose download
   only and authorize in the browser. Run `grove fixture inspect` with
   the fresh read-only grant against that run to check ownership.
4. Open the named fixture, choose it as root and select the empty local
   folder. Check direction, root and destination on the review screen.
   Login startup was checked by default. Turn it off for this temporary
   unit. Start sync and verify the baseline with `grove fixture verify`.
   Five files and three directories arrived. **Sync now** completed
   with five skips and no transfers.
5. Exit the desktop process. Verify the same daemon PID remains active.
   Apply the incremental manifest using the locked `fixture.ApplyChanges`
   call from the live incremental test with the original write grant.
   Check the unit's fragment and executable before restarting it with
   `systemctl --user restart groved@desktop2.service`. Verify the local
   tree against the incremental manifest. Two downloads, one update
   and three moves were recorded. Reopening the desktop showed the
   active service and a successful subsequent sync with no transfers.
6. Stop the disposable unit before remote cleanup. Check that it is
   disabled, remove only its unit file and reload the user manager.
   Run `grove fixture cleanup` with the dedicated write grant. Keep
   recovery records until cleanup succeeds. Remove only test-owned
   local paths and confirm the original service remains active.

The sandbox temporarily created `/tmp/.git` above the disposable state
directory. We reproduced a daemon exit with a desktop binding error
when the marker appeared. The daemon revalidates the profile and
registry paths when reading settings. Choose a stable private location
outside sandbox-managed directories for repeat runs. Keep the Git
safety check enabled. A clean restart without that marker completed a
no-op sync and stayed active for the 65-second observation with the UI
closed. All six files matched. Cleanup trashed 11 objects and removed the
test unit and private files. The original account remained active.

The separate user-manager test above passed with login startup both
enabled and disabled. This run used an extracted package and an existing
login session. It did not exercise a system-wide package transaction,
logout, graphical login autostart or reboot.

### Live Linux desktop acceptance on 2026-12-26

[GROV-2](https://torfstack.atlassian.net/browse/GROV-2) exercised commit
`098f452` on Linux. The following is a manual acceptance record using a
temporary Go harness, not a new test target. The operator approved Google
consent in the browser. The harness called the desktop setup methods
directly and used the built Wails app to inspect status and exercise exit.

1. Build with `mise run build-desktop`. Run the user-manager test above
   first. Use the dedicated test account and the live gate described above.
   With separate private XDG roots, call desktop sign-in for read-only and
   then read-write. Verify the signed-in direction and browse My Drive in
   each session. Confirm both resolve to the same root without logging IDs.
2. Seed the baseline through the fixture API under its run lock. Give the
   root a unique name so the picker can distinguish it. Use a separate
   empty destination, state directory and configuration directory per mode.
   Point the desktop manager at a unique user unit and fixture config.
   Use the built groved and set a five-second interval in the private
   daemon configuration before starting the unit.
3. With read-only access and login enabled, select only the nested folder.
   Verify the nested file arrives, the root-level file is absent and the
   service completes an attempt. Stop and disable the test unit.
4. With write access and login disabled, choose the entire fixture root.
   Inject one download error after receiving the media but before reporting
   success to the engine. Retry the interrupted setup and verify the full
   local manifest and a completed daemon attempt.
5. Open the two-way profile in the built desktop on Xvfb with a private
   session bus. Send the window close event and wait for process exit.
   Edit the existing nested file, wait for a background sync and read the
   bytes back independently from Drive. Stop the test unit, make competing
   local and remote edits, restart it and check the conflict count and
   relative path in desktop status and in the reopened window.
6. Stop and disable each fixture service, remove the unit files, reload
   the manager and check for leftover units and enablement links. Run
   ownership-checked fixture cleanup before removing the temporary profiles,
   token copies and screenshots. Preserve the dedicated test credential.

Both sign-ins and browsing passed after the dedicated refresh grant was
rejected and renewed. The first fixture layout hit the service-directory
overlap guard. A second run could not select the default fixture root.
Separating the directories and using a unique root name yielded a passing
79.24-second live run. All three runs completed fixture cleanup. No test
units or links remained. The existing desktop service stayed active.

The service manager reported active for the named fixture. The isolated
window showed the recorded mode, attempt and conflict details, but reported
service status unavailable because it could not query that unit on the
private bus. This run did not verify the normal service indicator, a fully
mouse-driven setup, a real login cycle, or a mid-stream network outage.

## Apple Silicon Companion acceptance

Run the following from the checkout in a graphical Mac session as an
ordinary user. Install Command Line Tools including Swift and use the pinned
mise tools. The task opens and closes real windows and temporarily loads
fixture jobs in the current GUI domain. Run it outside a presentation.

```sh
mise run test-macos-acceptance
```

The task builds the preview, setup and sync apps. It disables live testing
and isolated-vault mode, uses disposable profiles, a simulated Drive and
local HTTP servers, and runs the [launchd](#companion-launchd-lifecycle)
and notification window fixtures. It also draws menu template images with
AppKit and runs targeted engine, daemon and account tests. Check verbose
output for skipped cases. A volume that distinguishes a pair of names
cannot verify rejection of that alias. A root process cannot verify
ordinary local permission denial.

### Run on 2027-01-02

[GROV-161](https://torfstack.atlassian.net/browse/GROV-161) on Apple
Silicon, macOS 27.2.1 (26B131), from `fefdf2d` with the acceptance changes
in [issue #223](https://github.com/torfstack/grove/issues/223). The offline
task passed in 2 minutes 4 seconds. Native builds emitted deployment-target
and duplicate library warnings.

| Check | Result and scope |
| --- | --- |
| Preview, setup and sync | Passed native navigation and welcome screens. Both sync directions completed against simulated Drive. No Google consent or live Keychain grant. |
| Login and restart | Passed manual loading from runtime and login plists, reconnect, stop and restart in one session. Actual logout, login and reboot skipped to preserve the active session. |
| Sleep and wake | Passed simulated sleep gap and dropped-event hints, plus native FSEvents edits. No physical sleep cycle. |
| Offline recovery | Injected network-down error preserved the baseline and recorded a connection failure. The next scheduled scan downloaded the changed file. |
| Permissions | Mock HTTP 401 and 403 produced distinct authorization and permission failures. Restored access recovered on the next attempt. An unreadable local file stayed intact until its mode was restored. OS privacy prompts and live revocation skipped. |
| Case and Unicode | All six file, directory and mixed tests passed for case variants and composed versus decomposed accents. [Cleanup ordering](decisions/0074-validation-probe-aliases.md) fixed stuck probes. Existing bytes survived and retry with distinct names succeeded. |
| Interrupted transfers | Cancellation left no partial published file. A retry verified the download. An interrupted upload retained its stage and required two-way recovery. Interrupt, termination and forced exit during a fixture transfer all recovered after restart. |
| Single writer | A second daemon through a profile alias, manual sync, manual recovery and a second token session were excluded while the first writer held the profile. A restarted daemon acquired the released lease. |
| Two accounts | Concurrent simulated sync used separate credentials, profiles and destinations. With two paused launchd jobs, disconnect, reconnect and reset of the first preserved the second session. |
| Menu and alerts | Seven template icons produced fourteen distinct AppKit button renders across light and dark appearances. Simulated clicks reopened the two real windows, including during a concurrent denial. Real banners and physical menu interaction skipped. |

The tests closed their HTTP servers and windows, removed temporary profiles,
icon exports and copied apps, and unloaded the disposable agents. A post-run
check found zero `com.torfstack.groved.fixture-` jobs. Build outputs remain
under `bin/`. No live Drive data was created or removed.

### Interactive and live results on 2027-01-02

Follow-up to [issue #223](https://github.com/torfstack/grove/issues/223)
from `b5d7b47` with the packaging and alert changes. The host ran macOS
27.2.1 arm64. The disposable Apple Silicon guest ran macOS 15.7.7 (24G720)
with host-only networking, simulated Drive profiles and no Google credentials.

| Check | Result and scope |
| --- | --- |
| Login and reboot | With startup on, one paused helper held the lease before opening Grove. Reopening showed one menu and paused sync. Turning startup off kept the helper connected. After another logout and login there was no job or lease and Grove offered manual loading. Re-enabling and rebooting restored one paused helper. macOS showed a background item notice without requiring approval. |
| Menus and suspension | Both numbered menus worked in light and dark mode. With the fixture daemon, pausing Account 1 left Account 2 running. The same two processes retained their distinct locks and pause states after VM suspension. Guest macOS rejected sleep. Physical sleep with a watched edit remains unverified. |
| Notifications | The original helper targeted macOS 26.5 and LaunchServices refused it. Targeting 13.0 and ad hoc signing the nested bundle enabled the permission prompt. After allowing notifications, both account numbers were visible at the start of the titles. Actual clicks opened Account 2 for conflicts, then Account 1 for authorization. Runtime on macOS 13 itself was not tested. |
| Live Drive on host | After renewing the dedicated grant, `mise run test-live` passed initial and incremental sync, trash, revision pinning, conflict handling and two-way recovery. Documents and performance tests were skipped. |
| Bundled helper on host | A temporary adaptation of the periodic daemon test used the bundled helper, a private desktop registry and two-way watching. An unreachable proxy for that process alone produced a connection failure. After an offline edit, restarting without the proxy recovered the bytes on Drive. A subsequent watched edit was independently verified in 5.94 seconds. No-op reconciliation and shutdown passed. |
| Same-session recovery | A loopback proxy scoped to the helper rejected connection requests, then allowed encrypted connections to Google after a local edit. The same daemon session recovered the edited bytes on Drive twice. The first run later reported an unexpected modification time during a no-op check. The path was not captured. The repeat passed, including no-op checks, and both local file sets and contents matched. |

The offline acceptance suite passed again. The Companion test checks
the minimum OS in all three executables and verifies the Alerts signature.
Both alerts were cleared, startup disabled and both jobs unloaded. The
guest had zero helpers or login entries before removal. The VM, image cache,
temporary tools and successful local runs were removed. All recorded
remote objects were trashed. The expired grant left one pending create
without an ID. A complete query for its fixture found no objects. The
private recovery record was retained.

### Remaining interactive checks

Physical sleep with a watched edit still needs a disposable Mac. The full
sequence below repeats the completed login, menu and notification checks
and uses an interface disconnect in place of the process-only outage.

Use a disposable Mac user session and the [desktop guide](DESKTOP.md#macos-companion-on-apple-silicon).
For any live sync step, explicitly opt in using the
[dedicated test profile and fixture rules](#completion-criteria-for-the-first-testbed-implementation).
Use a new empty local directory outside Git and select only the root
created by that fixture. Do not share a credential with a running test.

1. Complete the [two-login check](#mac-companion-login-acceptance).
   Re-enable startup with the fixture paused, reboot the disposable test
   Mac, then verify the same single paused job before opening the window.
2. Resume two-way sync with local watching. Sleep the Mac between attempts,
   wake it and edit a fixture file. Check for one active writer, a completed
   scan and the expected bytes. Disconnect networking in the test session,
   make another edit, reconnect and verify recovery on the next scan.
3. Check both numbered menus in light and dark mode. Pause one account and
   confirm the other remains active. Run the
   [real banner check](#mac-companion-notification-acceptance).
4. Restore network and folder access, turn off startup and stop each test
   job. Clear test alerts and remove the test connections. Clean up only
   fixture-owned remote data with its original run record. Preserve private
   recovery records on failure. Record the OS, result, skips and cleanup
   without identifiers or credentials.

## Companion launchd lifecycle

Run `mise run test-macos-agent` in a graphical Mac session. The test
builds groved inside a temporary bundle, uses simulated Drive discovery,
pauses the profile before loading it and bootstraps a disposable job in
the current GUI domain. It checks lease exclusion, restart of a stopped
job, graceful shutdown, manual reload and cleanup. Login plists stay inside the disposable home.
See [service recovery](decisions/0069-macos-desktop-agent.md).

## Mac Companion notification acceptance

Use the Companion build in a disposable graphical Mac user session. These
commands exercise the real notification service without Drive credentials.
The first command can trigger a system permission prompt.

```sh
alerts="bin/companion/Grove.app/Contents/Helpers/Grove Alerts.app/Contents/MacOS/grove-alerts"
"$alerts" 2.conflicts conflicts
"$alerts" 1.failure authorization
```

Allow alerts. Check the two titles for the correct account numbers and
generic messages. Quit both windows with Cmd-Q, click account 2’s conflict
alert and verify that account 2 opens. Click account 1’s authorization alert
and verify focus moves to account 1. Clear the test alerts afterward.

```sh
"$alerts" 2.conflicts clear
"$alerts" 1.failure clear
```

## Mac Companion login acceptance

The disposable launchd test loads both copies of the helper job in one
session. To repeat GROV-157, use a disposable macOS user in
a graphical session, a fixture-owned profile and a stable app path.
Use the [Companion setup instructions](DEVELOPMENT.md#macos-companion-sync)
with the dedicated test account only when live testing is enabled.

1. Pause the helper. Enable **Start at login** and quit the UI. Log out of
   the disposable user, then log back in.
2. Before opening Grove, check the job’s exit status with
   `launchctl print "gui/$(id -u)/com.torfstack.groved.desktop" >/dev/null`.
   Expect success. Reopen Grove and verify one menu item and paused status.
3. Disable **Start at login**. Confirm the paused helper stays connected.
   Log out and back in. The same check should now report a missing job.
   Open Grove and confirm it offers manual loading and shows startup off.
4. Record the OS, result and any login approval prompts. Keep launchctl
   output and account details out of the report.

## Manual macOS checks

GitHub Actions uses Linux runners for pull requests and pushes to main.
Linux builds the CLI and daemon for Darwin arm64 without cgo, renders both
LaunchAgents and parses the property lists with Python. Native Go tests,
AppKit compilation and Apple's plist validation require a Mac.

On macOS, use a clean checkout with the pinned mise tools and Xcode command
line tools. Run the following from the repository root.

```sh
(
  set -eu
  mise run fmt
  git diff --exit-code
  mise run lint
  mise run test
  mise run test-race
  mise run build
  temp=$(mktemp -d)
  python3 contrib/macos/render-agent.py daemon --instance check --app "$PWD/bin/Grove.app" --config "$temp/config.json" --output "$temp/daemon.plist"
  python3 contrib/macos/render-agent.py tray --instance check --app "$PWD/bin/Grove.app" --profile "$temp/profile" --output "$temp/tray.plist"
  plutil -lint bin/Grove.app/Contents/Info.plist "$temp/daemon.plist" "$temp/tray.plist"
)
```

These commands leave the rendered plists in a temporary directory. They do
not install agents or verify login behavior or menu-bar interaction.

### Live Linux sync acceptance on 2026-12-28

[GROV-17](https://torfstack.atlassian.net/browse/GROV-17) tested Linux
commit `11ff50b` with the dedicated Google account. Use the live gate,
private token and runs directory described above. Run one suite at a time
so the daemon and foreground checks never compete for the same credential.

- Run `GROVE_SYSTEMD_LIVE_TEST=1 mise exec -- go test -count=1 -timeout 25m ./tests/live`.
  The systemd case uses a unique instance. The other daemon tests exercise
  periodic uploads and downloads, local watching and remote changes.
- Run `GROVE_DESKTOP_SYSTEMD_TEST=1 mise exec -- go test -count=1 ./internal/desktop ./cmd/groved`
  for desktop controls, disconnect recovery, the disposable user unit and
  private notification bus. These checks use test doubles for Google.
- Build with `mise run build-desktop`. Launch `grove-desktop --status` with
  private XDG directories, Xvfb and a private session bus. Verify the
  initial Google Drive connection screen before connecting any account.
  On this host WebKit failed to start with temporary paths under
  `/var/tmp`. Using `/tmp` directly worked.

The following additional steps use a temporary Go harness. They are outside
the standard test targets.

1. Seed and inspect the baseline fixture under its run lock. Give the
   root a unique name for the folder picker. Use a private registry and
   select only the nested folder. Verify the nested file arrives and a
   root-level sibling stays absent.
2. Preview and save an ignore rule covering the nested text file. Edit
   the existing file on both sides. Check each side independently after
   sync. Remove the matching rule and verify reconciliation blocks with
   both edits intact. Restore the original local bytes in the disposable
   profile and verify the remote edit downloads.
3. Set both limits to 32 KiB/s. Time the HTTP body reads for a 128 KiB
   upload and independently verify the cloud bytes. Replace the remote
   content, cancel mid-download and verify the previous
   file remains intact. Retry and check the download timing and bytes.
4. Make competing edits and start the built `groved` in desktop mode on
   a private session bus with a test notification service. Check the
   conflict message and stop the process before reviewing the conflict.
   Choose the cloud version, resume sync and compare both copies.
5. Copy the dedicated grant to a disposable desktop connection. Check
   account lookup against Google. Disconnect using a simulated service
   manager. Verify retained files, removal of the copied credential and
   a fresh setup screen. Place a copy of the same grant in the new
   credential location, browse the live fixture and populate a separate
   profile and destination. Keep the original test credential intact.

All 11 live Drive scenarios passed in the 508.93-second suite. Both desktop
and daemon package tests passed. The combined harness passed in 98.32 seconds.
Each capped transfer took 3.90 seconds, consistent with the 100 ms maximum
idle credit. Re-inclusion preserved both edits until reconciliation. The
canceled download preserved the previous file. The daemon delivered the
conflict alert and the cloud choice restored matching copies. Fresh setup
downloaded the selected file to the new destination.

The systemd test removed its run on success. The remaining 12 run records,
including the preliminary sync check, showed every fixture object trashed
before local cleanup. The disposable service instances and virtual display
directories were removed. This run did not test a second Google identity,
new browser consent, service switching on the real desktop unit, interactive
settings or the host notification panel.

## Packaged two-way desktop

Run `mise run test-packaged-ui` with the [guest prerequisites](#graphical-login-and-reboot).
Bun compiles a separate Vite entry point from committed HEAD with the
scripted UI driver. The Docker build uses this bundle and a loopback
Drive endpoint in a temporary copy of the same commit. It extracts the Debian
package into a disposable guest with no external network. The virtual X11
session uses fixture credentials and a fixed destination, skipping OAuth
and the native chooser. The actual Wails bridge starts the user service.

The Debian run selected one folder, excluded its sibling, downloaded a file,
changed the interval and uploaded a new file to the selected parent. After
competing edits, the driver chose the Drive version and confirmed. The guest
verified the bytes, restarted both processes, observed the saved interval
and changed it again. The first window saves a 15-second interval after
verifying zero remaining conflicts. The second saves 30 seconds. On the
next launch the driver selects **Reset Grove** for the guest destination.
The guest checks the fresh setup record, removed credential, service files,
activity, daemon status and reservation, and verifies that the client JSON
and both local files survived. Look for `GROVE_PACKAGE_RESET` followed by
`GROVE_PACKAGE_PASS`. The VM disk and test package are discarded. Docker
may keep reusable build images.

## Native Linux packages

Run `mise run test-packages` on x86-64 Linux with Docker, Git, Go and
network access. To select targets, run e.g. `mise run test-packages debian ubuntu`.
The default also includes `fedora` and `arch`. Each container builds
**committed HEAD**, installs 0.0.0, upgrades to 0.0.1 and checks the
layout at both versions. Temporary packages are removed on exit.
Docker can retain build images. Removal testing is a separate manual step.

[GROV-3](https://torfstack.atlassian.net/browse/GROV-3) used disposable
x86-64 containers for Debian 13, Ubuntu 24.04, Fedora 45 and Arch. Build
two [local packages](../contrib/linux/README.md) from the same source
with versions `0.0.1` and `0.0.2`. Install the first, upgrade to the
second and remove it with dpkg, DNF or pacman. Run
`sh contrib/linux/check-layout.sh /` after each installation from the
source root with desktop-file-utils and diffutils available. Check that
the four commands launch with `--help`, the menu entry points to the
desktop and icon, notices are present and the vendor template matches
the source. Linux CI extracts the Debian package for the layout check.

Each native test passed. Disposable config and profile files, destination
content, a private unit and its enablement link survived upgrade and
removal. Minimal container images omitted ordinary documentation, so
the packages now put notices under `/usr/share/licenses/grove` or in
`/usr/share/doc/grove/copyright` on Debian and Ubuntu.

A temporary harness used the two extracted Arch packages with the host
user manager and a unique instance. It stopped the first daemon, replaced
the executable at the same path, reloaded the manager, checked login
enablement and started the second daemon. It verified active ownership
and disabled login before cleanup. Both desktop versions registered
with a test StatusNotifierWatcher under Xvfb on private session buses
using prepared fixture state. These checks cover replacement and tray
registration separately from package transactions. They did not exercise
a full logout, a live Drive account or interactive menus on every distro.

## Desktop navigation

Run `mise run test-ui` with Python 3 and `chromium` on PATH. The task rebuilds
the frontend with Bun, then serves a temporary copy of the fixture and required assets on an ephemeral
loopback port. Each case uses a fresh browser profile. Expect PASS at
420 × 440, 460 × 560, 420 × 900, 760 × 900, 829 × 812 and 1000 × 900,
plus a second 760 × 900
run with dark mode and reduced motion. The fixture checks the actual
viewport and simulates a change in the native theme preference.

The Companion journey finds a recent upload, requests the local folder
once, checks exact attempt times and cancels a folder change without
saving. It checks horizontal overflow at each step and exercises 150%
text on the home and settings screens. The mock records the request
without launching a file manager. See [screenshot instructions](DEVELOPMENT.md#refresh-the-readme-screenshots)
for the two synthetic README images.

The [GROV-19 browser fixture](../tests/desktop/index.html) loads the
desktop assets with a simulated Wails bridge. Serve only the assets and
test files from a temporary directory on loopback. From the repository
root, run the following in a POSIX shell and open
`http://127.0.0.1:8090/tests/desktop/` in a browser with import maps.

```sh
(
  set -eu
  root=$(mktemp -d)
  trap 'rm -rf "$root"' EXIT
  mkdir -p "$root/cmd/grove-desktop" "$root/tests"
  cp -R cmd/grove-desktop/assets "$root/cmd/grove-desktop/"
  cp -R tests/desktop "$root/tests/"
  python3 -m http.server 8090 --bind 127.0.0.1 --directory "$root"
)
```

The title changes to PASS after all checks. The fixture uses synthetic
data and never starts a daemon. Repeat at 420, 460 and 760 pixels wide.
Verify that late polling replies leave the chosen page intact, that
pending transfers disappear when ownership is unavailable and that
canceling a confirmation leaves the previous action unchanged.

The synthetic Linux Companion session verified keyboard navigation to
**Settings → Schedule and startup**, opening a second account window and
reopening from the tray. Changing the desktop portal preference from dark
to light and back updated the running window.

Earlier desktop keyboard and layout checks exercised light and dark themes
and widths from 420 to 1024 pixels.
For isolated acceptance, use a temporary tagged build
(`go build -tags grove_desktop -o "$tmp/grove-desktop" ./cmd/grove-desktop`
with `tmp` set to a disposable directory), private XDG roots, Xvfb and a
private D-Bus session. This avoids restarting development services.

In the earlier checks, the unmodified build displayed first
run. A temporary build overriding only the status response displayed the
populated dashboard. The desktop, disposable systemd and tray tests ran
separately. These checks do not exercise live Google Drive.

## Configured desktop sign-in

For GROV-20, run the [desktop browser fixture](#desktop-navigation) at
all three widths. It exercises the unconfigured picker, configured download
sign-in, cancellation, two-way retry and advanced picker. Run
`mise run test-desktop` for client
precedence, invalid paths, scopes and PKCE. The test cancels at browser
launch without contacting Google. The normal Go suite checks package
field filtering and token preservation.

Build a [configured package](../contrib/linux/README.md#configure-google-sign-in)
with a synthetic installed client. Check the package file contains only
the two expected fields. Extracted Arch binaries under Xvfb found the
client mounted at the installed path with the developer override unset.
An unconfigured build offered file selection. The Linux CI package check
uses a synthetic Debian build. Keep all test credentials out of artifacts.

Live verification used a temporary Go harness and explicitly enabled
dedicated account access. With private temporary config and state, pass
the dedicated client path to the desktop bridge and check the account
identity against the existing test grant without printing either identity.
Approve download-only consent. Cancel a two-way attempt at browser launch,
compare the disposable token file byte for byte, then retry and approve
two-way consent. Verify the signed-in direction and account after both
successful attempts. All checks passed. The test discarded the temporary
connection and never started sync. The live check used the bridge directly,
separately from the package and graphical tests.

## Linux release dry run

Use the [local release command](../contrib/linux/README.md#versioned-builds)
for each distribution, then run `sha256sum -c ./*.sha256` inside each
output directory. The GROV-23 run on 9002a46 passed on Debian 13,
Ubuntu 24.04, Fedora 45 and Arch x86-64. The containers installed 0.0.0,
checked the layout and commands, upgraded to 0.0.2 and repeated those
checks. All four checksums verified. The packages use the client picker.
No tag or release was created.

## Sustained Linux sync

Run [GROV-24](spec/000037-sync-reliability-design.md) on Linux with
the pinned Go toolchain and a private writable temporary directory outside
Git. The larger fixture writes many profile snapshots. The reliability task uses a memory-backed
directory at `/dev/shm`. Check available space before running it. Only the
console login task requires Docker.

```sh
mise run test-reliability
mise run test-login
```

On 2026-12-28 each profile populated 1,000 files, then ran for two minutes
with a minimum of 12 cycles. Both completed 37 cycles with four injections
of three offline attempts, an incomplete listing and an interrupted read.
Each healthy retry converged. The final no-op made no transfers, and every
local file matched the synthetic remote. The two-way case then preserved
a conflicting edit on each side across two more passes.

| Mode | Seconds including setup | Download attempts | Uploads | Process heap at completion |
| --- | ---: | ---: | ---: | ---: |
| Download | 126.81 | 1041 | 0 | 7,821,208 bytes |
| Two-way | 132.59 | 1042 | 6 | 3,962,704 bytes |

Heap samples include both parallel cases and are point measurements.
An earlier run hit the private-path guard under /tmp. The isolated run
above passed without changing the guard. No repeatable sync defect surfaced.

The process test rejected a second writer, interrupted active transfers
with SIGINT, SIGTERM and SIGKILL and recovered the edited file after restart.
The login script starts two successive console logins in a disposable Debian
container without external networking. Its shell profile starts the test
helper in each session. The second session downloads changed bytes into the
existing destination. This excludes graphical autostart and systemd boot.
Go removes test directories and the script removes the test executable
and container. No Google account or live Drive fixtures are used.

## Graphical login and reboot

[Design](spec/000041-login-reboot-design.md) · [Plan](implementation-plans/000041-login-reboot-plan.md)

Run `mise run test-login-reboot` from the repository root on Linux
x86-64 with Git, Docker and the pinned Go toolchain. The build downloads
Debian packages and Go modules. Allow several GB of Docker storage.
The disposable VM uses 2 GiB of RAM, two emulated CPUs and a 3 GiB disk.
No host display, KVM device, systemd user manager or Google account is
needed. The test is opt-in. Run it from a trusted checkout.

The wrapper builds Grove from `git archive HEAD`, so commit source changes
before testing them. The Dockerfiles and wrapper come from the working
tree. Inside the build container the test changes the daemon's Drive
endpoint to a loopback server. This build stays in temporary storage.
The VM runs in a separate container without networking, host session
mounts or access to host devices. Its virtual disk is discarded when the
container exits. Docker retains cached images for subsequent builds.

The fixture prepares a download profile and login settings. A systemd
user unit starts sync. A separate XDG autostart entry runs
`grove-desktop --tray-only` through dex in a LightDM X11 session. The
test verifies that the mock watcher receives the tray registration and
that the StatusNotifierItem responds on the session bus. It terminates
the desktop and waits for another completed attempt from the same
daemon PID. Before requesting a reboot the guest script checks the VM
type, guest hostname and a test flag on the guest kernel command line.

On the next boot the server checks the previous download before offering
changed bytes. The session checks repeat. Look for `GROVE_GUEST_REBOOT`
and `GROVE_GUEST_PASS` on the serial console. Success requires a different
kernel boot ID, both expected revisions and a clean runner exit.

The 2026-12-28 run passed on Debian 13 with LightDM, Openbox and the
Xorg dummy driver. The guest reused the profile and advanced from
revision 2 to 3. This covers configured startup and independence of the
two processes. Physical display rendering, real panel behavior, Wayland
sessions and live Google authorization are outside the simulation.

## Large-tree performance

[GROV-25](spec/000038-destination-validation-design.md) followed up on
timeouts in additional disk-backed and race runs of the sustained test.
A local CPU profile of one population, an idle scan, three replacements
and one explicit destination check on c3c4f64 attributed 75% of sampled
CPU to destination validation. Each file probe rewrote the growing list
of identities, full probe snapshot and baseline. Indented JSON encoding
accounted for 76% of sampled CPU, overlapping that validation time.

A temporary timing harness used the same 1,000-file synthetic tree under
/dev/shm. It summed state.json file sizes after each successful save
during the explicit full probe. These are local observations.

| Operation | Before | After |
| --- | ---: | ---: |
| Population | 3.71 s | 1.21 s |
| Idle scan | 14 ms | 15 ms |
| Update one existing file | 2.82–3.05 s | 24–28 ms |
| Full file name probe | 3.12 s | 74 ms |
| Full probe state saves | 1,005 | 37 |
| Full probe bytes written | 1,000.9 MB | 25.1 MB |

Use the [sustained test](#sustained-linux-sync) for end-to-end comparisons.
Its two-minute update period begins after population. Additional variants
use the original timeouts and keep live Drive disabled.

```sh
GROVE_RELIABILITY=1 go test -race -timeout 15m -exec 'env TMPDIR=/dev/shm' -count=1 -v -run '^TestSustainedSync$' ./internal/syncengine
TMPDIR=/var/tmp GROVE_RELIABILITY=1 go test -count=1 -v -run '^TestSustainedSync$' ./internal/syncengine
```

The regular memory-backed run passed in 121.83 seconds with 3,276
download and 3,113 two-way cycles. The race run passed in 145.45 seconds
with 351 and 335 cycles respectively. The original race run timed out at
15 minutes. Both regular and instrumented workloads verified the complete
local tree, expected upload count and conflict preservation.

The disk-backed run passed in 254.93 seconds with 200 download cycles
and 198 two-way cycles. Initial population still accounted for roughly
half the elapsed time. The earlier disk run of the preliminary harness
timed out at ten minutes. These runs used synthetic files and concurrent
profiles on one Linux host. Storage and instrumentation affect timings.

## Offline sync benchmarks

[Design](spec/000040-sync-benchmarks-design.md) · [Plan](implementation-plans/000040-sync-benchmarks-plan.md)

Run `mise run bench` to measure the download engine with synthetic Drive
data and real temporary files. Go tests compile the benchmarks but only
run them on request. Use a private temporary location outside Git.
On Linux, repeat the memory-backed baseline with the following command.

```sh
mise run bench -- -count=5 -exec 'env TMPDIR=/dev/shm'
```

The flat case places 1,000 files in the root. The nested case distributes
the same files across ten groups, each with ten folders of ten files.
Initial sync uses a fresh profile, registry and destination every time.
Idle and update start from a populated tree. Each update changes the
content and revision of one existing file without changing its size.
Timing covers the engine run including local scans and durable profile
writes. Fixture setup, remote edits and checking every local file are
outside the timer. Each iteration checks operation counts and actual
download calls. Idle expects zero transfers and update expects one.

### Baseline on 2026-12-28

Linux amd64, Intel Core i7-12700K, Go 1.27.2, GOMAXPROCS 20, tmpfs at
`/dev/shm`. Each column shows the median of five Go benchmark samples.
Allocated MB uses decimal units and measures cumulative allocation per
operation, which can exceed peak memory usage.

| Layout | Phase | ms/op | MB/op | allocs/op |
| --- | --- | ---: | ---: | ---: |
| Flat | Initial | 1230.40 | 676.95 | 229652 |
| Flat | Idle | 14.71 | 40.57 | 36781 |
| Flat | Update | 26.72 | 50.27 | 39003 |
| Nested | Initial | 1553.89 | 877.93 | 337296 |
| Nested | Idle | 21.61 | 43.11 | 60024 |
| Nested | Update | 44.71 | 53.05 | 62578 |

Compare repeated samples on the same host, filesystem and Go version.
For a focused comparison, append `-bench '^BenchmarkSync$/./^Update$'`
to the command. Disk sync costs can substantially increase runtime.
Use the [live workload](#live-drive-performance) for Drive request counts
and network timings. These local medians are reference points without a
CI pass threshold.

## Initial read scaling

Run the flat 1 KiB file workload with the real Drive client and an in-memory HTTP transport. The fixture returns the full listing in one response and adds no network delay. Each run checks the transfer count and all local bytes. On Linux with enough tmpfs space, use the following command.

```sh
mise exec -- go test -exec 'env TMPDIR=/dev/shm' -run '^$' -bench '^BenchmarkInitialReads$' -benchtime=1x -timeout 30m ./internal/syncengine
```

On 2026-12-29 the 16-file default took 1.198 s for 1,000 files and 101.116 s for 10,000 files on the same host as the baseline above. Cumulative allocations were 712 MB and 72.39 GB respectively. In a separate three-iteration 1,000-file CPU profile, saving profile state accounted for 80.5% of samples including JSON serialization. Each journal transition rewrote the growing baseline.

With [initial checkpoints](decisions/0047-initial-checkpoints.md), five repetitions of the same benchmark on the same host gave these medians. Add `-count=5` to reproduce. The earlier baseline is a single sample.

| Files | Earlier time | Checkpoint time | Earlier allocation | Checkpoint allocation |
| ---: | ---: | ---: | ---: | ---: |
| 1,000 | 1.198 s | 0.146 s | 712 MB | 72.7 MB |
| 10,000 | 101.116 s | 1.306 s | 72.39 GB | 732.4 MB |

The five 10,000-file runs ranged from 1.284 to 1.318 s. Allocation is cumulative. These timings isolate local work on tmpfs with simulated Drive responses and exclude live network and physical disk latency.

Run `mise exec -- go test -race -run '^Test(InitialState|InitialProbe|FileIndexInitial|PublicationCrash|DiskFullMidDownload)' ./internal/syncengine` on Linux. Child exits after syncing a block and after publishing its reference must recover exactly the previous and new counts respectively. The other cases check partial appends, blocked writes, missing or corrupt history, profile inspection, file manager reads, probe ownership, and final compaction.

A separate dedicated 101-file Drive run with checkpoints took 11.614 s for initial population. It made 2 list, 123 metadata and 101 media requests. This is slower than the earlier 8.858 s sample at the same concurrency, with 21 extra metadata requests. The counters include retries and freshness checks and do not distinguish them. The offline improvement does not establish a live speedup.

## Live Drive performance

[Design](spec/000039-live-performance-design.md) · [Plan](implementation-plans/000039-live-performance-plan.md)

Use the dedicated test account with write access. Set the absolute
`GROVE_TEST_TOKEN_FILE` and `GROVE_TEST_RUNS_DIR` paths as for the
[ordinary live suite](#completion-criteria-for-the-first-testbed-implementation).
Allow for hundreds of Drive requests including setup and cleanup.

```sh
GROVE_LIVE_TEST=1 GROVE_PERFORMANCE_LIVE_TEST=1 mise run test-live-performance
```

This seeds a private folder with 101 distinct 1 KiB files. The sync
client uses its default page size of 100. After initial population the
fixture replaces one file with new bytes of the same length. Three more
syncs run without edits. Each timed interval covers one `Service.Run`.
Request counts include Drive GET attempts including retries. They exclude
OAuth, fixture operations and independent checks of the local tree and
SHA-256 hashes. The test allows 20 minutes for the workload and another
eight for ownership-checked cleanup, even after a failure. If cleanup
fails, preserve the reported private run directory for recovery.

### Drive verification after stalls

The gated test now reports HTTP 429 and 5xx retries by request type and the longest media and metadata times to response headers. For successful initial runs on this flat fixture, subtract metadata retries, one root lookup and 101 mandatory checks from total metadata attempts to estimate repeat checks. The old 11.614 s run lacks the breakdown needed to explain its 21 extra attempts.

For [issue 89](https://github.com/torfstack/grove/issues/89), a temporary Go test overlay compared the queue at `0e6d97d` with [delayed verification](decisions/0048-drive-latency.md). Each trial used fresh local state and the same remote files. The two delayed trials slept for two seconds before sending the first file's media request. Every row had two list requests, 101 media requests and zero HTTP retries.

| Queue | Window | Added delay | Elapsed | Metadata attempts | Repeat checks |
| --- | ---: | ---: | ---: | ---: | ---: |
| Previous | 16 | — | 9.323 s | 104 | 2 |
| Revised | 16 | — | 8.713 s | 102 | 0 |
| Revised | 32 | — | 9.337 s | 105 | 3 |
| Revised | 32 | — | 8.569 s | 102 | 0 |
| Revised | 16 | — | 8.631 s | 102 | 0 |
| Previous | 16 | — | 8.605 s | 102 | 0 |
| Previous | 16 | 2 s | 10.698 s | 113 | 11 |
| Revised | 16 | 2 s | 10.612 s | 102 | 0 |
| Revised | 16 | — | 8.864 s | 102 | 0 |

The final initial run spent a summed 47.215 s waiting for media headers and 22.571 s for metadata headers, much of it concurrent. The delayed pair saved 11 requests with little change in elapsed time. These samples establish neither a consistent speedup nor an advantage for 32 files. Reproduce the stall cases offline with `mise exec -- go test -run TestInitialReadRefreshAfterStall ./internal/syncengine`.

### Grouping metadata checks

[Issue 91](https://github.com/torfstack/grove/issues/91) tests whether fewer HTTP requests improve elapsed time. The 205-request baseline includes two list pages, one root lookup, 101 downloads and 101 post-transfer metadata checks. [Drive batching](https://developers.google.com/workspace/drive/api/guides/performance#batch-requests) excludes media and counts each enclosed call toward quota. With at most 12 outstanding verifications, even perfectly filled batches would need nine metadata requests, for 113 HTTP requests overall before retries or refreshes.

A temporary Go test overlay at `6f5c2ca` grouped metadata GETs arriving within 10 or 40 ms of the first waiting GET. Single requests went directly to Drive. The overlay sent groups as multipart requests and returned the individual responses in order to the existing client. Each trial used fresh local state and the same remote files, a 16-file window and the existing post-transfer checks. The experiment leaves the normal live command unchanged.

| Grouping delay in trial order | HTTP requests | Drive calls | Repeat checks | Elapsed |
| --- | ---: | ---: | ---: | ---: |
| Off | 254 | 254 | 49 | 13.039 s |
| 10 ms | 167 | 205 | 0 | 8.855 s |
| 40 ms | 157 | 205 | 0 | 9.015 s |
| 40 ms | 164 | 205 | 0 | 8.756 s |
| 10 ms | 169 | 205 | 0 | 8.660 s |
| Off | 205 | 205 | 0 | 8.413 s |

All six local trees verified. There were no HTTP retries. The first run's slowest metadata response took 1.141 s. Its 49 repeat checks make it a poor baseline for isolating the cost of grouping. At equal Drive call counts, grouping saved 36–48 HTTP requests. All four grouped runs took longer than the final ungrouped run and overlapped earlier ordinary timings. These samples do not establish whether grouping prevents refreshes. Keep independent reads as in [decision 46](decisions/0046-verified-reads.md). A useful next experiment would measure time spent waiting for earlier files, metadata and local publication separately.

#### Response time variation

A separate temporary offline test used the sync engine with 101 synthetic 1 KiB files, a 16-file window, 576 ms for listing and 221 ms for the root. Go simulated time excludes real filesystem and CPU time. The uniform delays approximate the per-request means from the 8.864 s run. For the variable case, files numbered 7, 15, …, 95 starting at zero took 901 ms for media and 571 ms for verification. Other files took 405 ms and 171 ms respectively. The distribution is illustrative. We did not record individual live response times.

| Simulated delays | With all 101 checks | With all checks responding instantly |
| --- | ---: | ---: |
| Uniform 467 ms media and 221 ms verification | 5.613 s | 4.066 s |
| Every eighth file slower | 9.800 s | 6.203 s |

With similar average delays, slow files can hold up ordered publication and admission of new downloads. Even instantaneous verification missed five seconds in the variable case. The simulation tests sensitivity to timing and cannot attribute delays in a particular live run.

### Ordered queue and storage timing

[Issue 93](https://github.com/torfstack/grove/issues/93) compared the existing queue with a temporary prototype at `7b8e30c`. The prototype assigned successive downloads to 16 slots in rotation. Each slot could start another download when its previous transfer finished, even while the writer was busy with earlier files. The prototype allowed up to 32 or 48 pending files within the same 4 MiB limit. Verification still looked ahead 12 files. In the [variable delay simulation](#response-time-variation), both prototypes took 6.945 s versus 9.800 s by default and 5.955 s with the existing 32-file option. Simulated time omits actual disk waits.

The live comparison used one disposable fixture and fresh profiles. All eight initial runs verified 101 files with 205 requests and zero retries or refreshes. The table shows wall time in seconds in trial order. Media wait ends when the current download finishes. Check wait covers the remaining wait for the worker and any synchronous recheck. Both measure time blocked in the writer. Other loop time includes journaling, hashing and publication. Total time also includes scanning, destination validation and finalization outside the loop.

| Queue | Media wait | Check wait | Other loop time | Total |
| --- | ---: | ---: | ---: | ---: |
| Default 16 | 0.410 | 0.302 | 6.845 | 8.674 |
| 16 slots, 32 pending | 0.468 | 0.532 | 6.921 | 8.978 |
| 16 slots, 48 pending | 0.372 | 0.322 | 6.870 | 8.589 |
| Existing 32 | 0.524 | 0.203 | 6.880 | 8.696 |
| Existing 32 | 0.490 | 0.250 | 6.868 | 8.676 |
| 16 slots, 48 pending | 0.492 | 0.213 | 6.920 | 8.605 |
| 16 slots, 32 pending | 0.375 | 0.322 | 6.819 | 8.531 |
| Default 16 | 0.474 | 0.203 | 6.895 | 8.566 |

Keep the 16-file default. Extra read-ahead gave no clear live improvement. Even removing all measured writer waits would leave over six seconds of work in the loop on this host.

#### Reproduce the local storage cost

Run `mise run bench-initial-storage` for three single-iteration samples of the [offline workload](#initial-read-scaling) at 101 files. Set `TMPDIR` to an existing writable directory on the filesystem of interest outside a Git checkout. Go also needs a location for its executable build output. If the test filesystem is mounted noexec, set `GOTMPDIR` to a separate executable temporary directory. Both the synthetic profile and destination use the selected test filesystem. No credentials or Drive access are needed.

On this host the median was 14.27 ms on tmpfs and 7.047 s on the ext4 filesystem used for live tests. These are separate runs with no network delay. Filesystem, hardware and concurrent writes can change the result substantially.

To count durability calls on Linux, select the same disk-backed `TMPDIR` and run the compiled benchmark under strace. The summary includes test process setup and teardown. Tracing adds overhead.

```sh
mise exec -- go test -exec 'strace -f -qq -c -w -e trace=fsync' -run '^$' -bench '^BenchmarkInitialReads$/^101$' -benchtime=1x ./internal/syncengine
```

The summary counted 1,151 calls in 7.009 s. A separate per-thread trace grouped all 1,151 calls by file descriptor path.

| Target | Calls | Summed time |
| --- | ---: | ---: |
| Profile state files and profile directory | 831 | 5.071 s |
| Initial history file | 11 | 0.067 s |
| Destination directories and files | 307 | 1.887 s |
| Registry file and directory | 2 | 0.021 s |

Each named initial download records intent, the temporary file identity, verification and completion. Each profile replacement syncs the new state file and the directory after rename. That accounts for 808 calls across 101 downloads before setup and finalization. [Initial checkpoints](decisions/0047-initial-checkpoints.md) reduced serialization while preserving these recovery boundaries.

### Anonymous staging on Linux

[Issue 95](https://github.com/torfstack/grove/issues/95) uses [unnamed files](decisions/0049-anonymous-download.md) on supporting Linux filesystems. Run the same [storage benchmark and trace](#reproduce-the-local-storage-cost) as above. On the same ext4 filesystem the three offline runs took 3.962, 3.968 and 3.989 s. The median fell from 7.047 to 3.968 s. The trace counted 646 sync calls, down from 1,151. Each unnamed file avoids two profile replacements and one temporary directory sync. The file contents, verified record, published directory entry and completion remain durable.

A temporary test overlay disabled anonymous staging in the two control runs and varied the existing read window. Each trial used fresh local state and the same dedicated 101-file fixture. Each verified all local bytes with 205 requests and no retries or refreshes.

| Staging in trial order | Read window | Initial time |
| --- | ---: | ---: |
| Named | 16 | 8.783 s |
| Anonymous | 16 | 7.183 s |
| Anonymous | 32 | 6.629 s |
| Anonymous | 32 | 5.775 s |
| Anonymous | 16 | 7.200 s |
| Named | 16 | 8.448 s |
| Anonymous | 16 | 6.488 s |

These are samples from one host and network. Keep the 16-file default pending more evidence about the tradeoff between latency and wasted transfers after failure. The five-second goal remains open.

Run `mise exec -- go test -v -run '^Test(AnonymousDownload|PublicationCrash|ActivityDownloadAndRetry)$' ./internal/syncengine`. On Linux, check that the anonymous cases ran on a supporting filesystem. The subprocess tests exit after the verified save and after publication before the completion save. Physical power loss remains untested.

### Combined initial journal saves

[Issue 97](https://github.com/torfstack/grove/issues/97) combines [adjacent saves](decisions/0050-combined-journal.md) when the next anonymous download is ready. Using the [same storage commands](#reproduce-the-local-storage-cost) on ext4, three offline trials took 2.756, 2.761 and 2.747 s. The median fell from 3.968 to 2.756 s. The trace counted 446 sync calls versus 646. Combining all 100 adjacent pairs saved 100 profile replacements, each requiring two sync calls. Scheduling and storage latency affect how many pairs qualify.

A temporary test overlay counted initial writer saves including destination probes and finalization. It disabled combining in the control trials. Each row used a fresh profile and verified all local files against the same 101-file fixture. Times are in trial order. All rows made 205 Drive requests plus the listed refreshes. There were no HTTP retries.

| Saves | Window | Profile saves | Refreshes | Elapsed |
| --- | ---: | ---: | ---: | ---: |
| Separate | 16 | 212 | 0 | 6.908 s |
| Combined | 16 | 131 | 0 | 7.269 s |
| Combined | 32 | 121 | 0 | 5.446 s |
| Separate | 32 | 212 | 0 | 5.530 s |
| Separate | 32 | 212 | 11 | 9.343 s |
| Combined | 32 | 122 | 0 | 4.710 s |
| Combined | 16 | 130 | 0 | 6.853 s |
| Separate | 16 | 212 | 0 | 7.298 s |
| Combined | 32 | 125 | 11 | 8.298 s |
| Combined | 16 | 149 | 0 | 6.357 s |

At 16 files, combining saved 63–82 profile replacements. The timing ranges overlap. At 32 files one run beat five seconds, but two of the five trials had metadata calls over three seconds and needed extra checks. These samples cannot establish the cause of the stalls. Retain the 16-file default and its smaller limit on speculative transfers.

On Linux run `mise exec -- go test -race -run '^TestCombined' ./internal/syncengine` on a filesystem supporting anonymous staging. Process exits immediately before and after the combined save check recovery when file 32 fills a history block. Tests also cover a failed save that reached disk, stale observations, stalled reads, cancellation and incorrect bytes. Physical power loss remains untested.

### Comparing initial read windows

Add `GROVE_PERFORMANCE_SWEEP=1` to the gated command above to run four additional initial syncs. Each uses a fresh directory, registry and profile on the same fixture. The limit controls simultaneous file reads. The [verification window](decisions/0046-verified-reads.md) separately bounds metadata lookahead. Each run verifies all local files. Times to response headers are sums across requests, so overlapping work can exceed wall time. The sums exclude response body reads.

The first version started every verification immediately after media transfer. Windows of 4, 8 and 16 took 21.360, 12.121 and 8.642 s. At 32, serial refresh of aged results increased metadata requests from 102 to 188 and elapsed time to 31.067 s. A repeat took 31.908 s with 195 metadata calls. This motivated the separate verification window and concurrent refresh.

On 2026-12-29 a second dedicated-account fixture with the revised scheduler gave the following results. Each row downloaded 101 files of 1 KiB each with 2 list, 102 metadata and 101 media requests. All local hashes matched.

| Files in flight | Wall time | Sum of list waits | Sum of metadata waits | Sum of media waits |
| ---: | ---: | ---: | ---: | ---: |
| 4 | 22.086 s | 803 ms | 24.414 s | 51.697 s |
| 8 | 13.096 s | 785 ms | 24.122 s | 50.388 s |
| 16 | 8.858 s | 869 ms | 22.623 s | 49.174 s |
| 32 | 8.796 s | 622 ms | 22.838 s | 61.584 s |
| 32 repeat | 8.732 s | 630 ms | 22.604 s | 55.596 s |

After the 32-file repeat, a single replacement took 2.128 s with one media request. Idle sync took 821, 865 and 1,011 ms with zero media requests. The 16-file default was chosen after these trials. The 34.186 s baseline used four overlapping media requests and serial verification on an earlier fixture. Network variation and trial order limit comparisons. No trial reached five seconds.

### Dedicated-account results on 2026-12-28

A temporary Go overlay ran the sync engine from `c3c4f64` alongside
`0ecb140` on the same Drive fixture, with separate local trees and
profiles. The earlier engine populated first, the current one applied
the edit first, and idle runs alternated. The command above measures
only the checked-out engine.

| Sync | Before GROV-25 | After GROV-25 | Requests per run | List | Metadata | Media |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Initial | 105.498 s | 102.054 s | 205 | 2 | 102 | 101 |
| One replacement | 4.321 s | 2.171 s | 6 | 2 | 3 | 1 |
| Idle (median of three) | 861 ms | 930 ms | 3 | 2 | 1 | 0 |

All local checks passed and cleanup trashed the 102 fixture objects.
Request counts matched across versions. Idle times ranged from 787 to
893 ms before and 874 to 957 ms after. A single initial sync and edit
per engine cannot separate the effects of local changes, run order and
network latency. The 101-file tree exercises pagination with small files.
It does not measure large-file throughput or daemon polling.

### After concurrent initial media reads on 2026-12-29

The [four-file window](decisions/0040-initial-media.md) at `38002e6` populated a fresh 101-file tree in 34.186 s. One replacement took 2.265 s. Idle runs took 816, 914 and 865 ms. The list, metadata and media counts for each phase matched the previous table. Content verification and cleanup of all 102 objects passed.

The initial pass took about one third of the previous 102.054 s on a different run. Network conditions and other intervening changes limit attribution. Initial sync still makes 102 metadata requests, which remain serial. Measure that phase separately before changing the post-download safety checks.

## Linux storage and crash recovery

Run the [storage acceptance cases](spec/000043-storage-recovery-design.md)
with the offline suite or select them directly.

```sh
mise exec -- go test -count=1 -run '^Test(DiskFullMidDownload|CorruptProfilePreservesEdits|PublicationCrash)$' ./internal/syncengine
```

The media fixture injects ENOSPC after four bytes. A child exits without
cleanup after saving verified intent or immediately before committing
the published file. These checks cover process loss and a simulated
write failure. They do not simulate device failure or power loss.

For a full volume, stop the affected service and free space outside
the sync tree and profile. Retry normal sync with the same profile.
Keep temporary files and journals in place. If a local file conflicts,
preserve a separate copy before deciding which version to keep.
For malformed state, keep sync stopped, preserve the profile and local
files privately, and investigate the damage. Do not delete the state
record or initialize a new profile over the existing files.

## Native Wayland sessions

Run `mise run test-wayland` from a committed checkout on Linux x86_64 with Docker, Go and space for two desktop environments and a temporary 6 GiB guest disk. The first run downloads Debian packages and Go modules. The task builds from HEAD with a loopback Drive endpoint. Each QEMU boot uses software rendering, a new home, a private session bus and no network adapter. Do not invoke guest entry points on the host.

- GNOME Shell uses a virtual monitor without tray extensions. Grove must report that it is waiting for a tray host and still open its window.
- KDE uses KWin nested on a separate headless Wayland display. Start kded6 with the Plasma session environment before plasmashell. The watcher must list the D-Bus owner of Grove's tray item. Plasma's notification widget needs plasma-pa.
- Both sessions require a native Grove toplevel, a second status launch while the first process stays alive, a notification ID from the desktop service and a new completed sync after the window process exits.

Check both independent daemon PASS lines. The task removes its temporary files and containers. Docker retains the build images. This checks compositor and D-Bus behavior with synthetic data. Pixel visibility, physical input, hardware acceleration and display-manager login need separate checks. See [the acceptance design](spec/000046-wayland-design.md).

## File manager packages

Run `mise run test-file-managers` on Linux x86-64 with Docker. Build the committed Grove desktop, shared helper and both extensions in Debian 13 containers. Runtime verification uses a disposable home and no network adapter. Xvfb hosts real Nautilus and Dolphin with a synthetic second account. A fixture holds the daemon lease and publishes a status record. Color checks sample screenshots before and after releasing the lease. A stand-in for the desktop captures the status menu arguments. The test also checks refusal without a verified service and uninstalls the add-ons while preserving the fixture. The test does not start a systemd user manager or access Google. Docker keeps the build images.

For Ubuntu 24.04, Fedora 45 and Arch Linux, run `bash tests/filemanagers/distros.sh ubuntu`, substituting `fedora` or `arch` as needed. Each command builds the committed desktop and add-ons, installs them inside a disposable Docker container, creates the Nautilus provider, loads both Qt modules and removes the add-ons while checking the desktop remains installed. The same Xvfb session checks rendered emblems and status actions before removal. These containers use the network for package installation. Run all three with `mise run test-file-managers-distros`.

## Live Google documents

Use the same dedicated writable token and private runs directory as the [live performance test](#live-drive-performance). Run the tests sequentially. The extra browser gate uses fresh headless Chromium profiles and contacts Google without signing in.

```sh
GROVE_LIVE_TEST=1 GROVE_DOCUMENTS_LIVE_TEST=1 GROVE_BROWSER_LIVE_TEST=1 \
  mise exec -- go test -count=1 -timeout 15m -v -run '^TestDocumentsLive$' ./tests/live
```

The test seeds a private folder with a blank Doc, Sheet and Slides presentation. It checks editor links, PDF headers, Office archives and preservation of an edited local copy after a metadata version change. If Drive changes a document during export, the test allows two fresh scans. It uses the fixture ownership journal for cleanup. Retain the private run directory if cleanup fails.

## Native OAuth storage

Run `mise run test-credentials` on Linux with dbus-run-session and gnome-keyring-daemon installed. It creates a private home, runtime directory and session bus, then runs synthetic OAuth and daemon process tests. The locked-login test uses GNOME’s test-only master password interface in the disposable session. It never needs a real Google account. Test KWallet separately in a disposable Plasma session with Secret Service enabled and a default wallet. Use `GROVE_ISOLATED_VAULT=1 go test -count=1 -run '^TestNativeSession$' ./internal/auth` there or on an ephemeral macOS runner. This creates and removes two synthetic items and checks refresh from a child process. Do not point these tests at a personal keyring.
