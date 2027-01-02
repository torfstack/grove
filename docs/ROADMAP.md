# Roadmap

## macOS Companion

[GROV-152](https://torfstack.atlassian.net/browse/GROV-152) starts with
[a simulated desktop window](DEVELOPMENT.md#macos-companion-preview).
[Verified launchd control](decisions/0069-macos-desktop-agent.md) (GROV-154) and
[sign-in and folder review](DEVELOPMENT.md#macos-companion-setup) (GROV-155) support
[background sync and controls](DEVELOPMENT.md#macos-companion-sync)
(GROV-156). The [menu bar, window and login preferences](decisions/0070-macos-companion-menu.md)
(GROV-157) passed both login cycles. [Two accounts and safe removal](decisions/0071-macos-account-removal.md)
are implemented in GROV-158. [Local watching](decisions/0072-macos-local-watching.md)
is available in GROV-159. [Account-specific notifications](decisions/0073-macos-notifications.md)
are implemented in GROV-160. The [offline Apple Silicon checks](TESTBED.md#apple-silicon-companion-acceptance)
passed. [Physical sleep verification](TESTBED.md#remaining-interactive-checks)
remains open in GROV-161 before distribution,
updates and optional Finder integration.

The first [Companion](decisions/0062-companion.md) phase delivers
[the everyday window and settings](implementation-plans/000058-companion-plan.md).
[Proposed later phases](spec/000058-companion-design.md#proposed-delivery-order-and-acceptance)
cover review and tray controls, onboarding and disk limits, file explanations
and broader shared downloads. [Folder shortcuts](decisions/0067-shared-access.md)
now support browser access, one offline copy per target and opt-in
two-way sync for additions and edits. Filesystem streaming remains open.

[GROV-151](https://torfstack.atlassian.net/browse/GROV-151) adds
[direct shared browsing and offline selection](decisions/0068-shared-browser.md).
[GROV-150](https://torfstack.atlassian.net/browse/GROV-150) keeps
the Home and Settings header aligned.

[GROV-149](https://torfstack.atlassian.net/browse/GROV-149) extends [local watching](decisions/0060-desktop-watching.md) to Linux desktop two-way accounts.

[GROV-139](https://torfstack.atlassian.net/browse/GROV-139) prioritizes installation, desktop onboarding, screenshots, graphical file manager acceptance and signed update rehearsals. Public distribution awaits the [publisher decisions](decisions/0043-release-readiness.md#owner-decisions-before-distribution).

[GROV-132](https://torfstack.atlassian.net/browse/GROV-132) adds [OS credential storage](decisions/0057-native-credentials.md) for Linux first and macOS CLI builds with cgo.

[GROV-106](https://torfstack.atlassian.net/browse/GROV-106) followed the [sync architecture audit](SYNC-ARCHITECTURE-AUDIT.md) with restart tests, persistence fixes, [transfer boundaries](decisions/0055-transfer-boundaries.md), duplication review and [architecture checks](decisions/0056-architecture-checks.md).

The [Linux private beta](https://torfstack.atlassian.net/browse/GROV-33) starts with [initial download speed](spec/000042-initial-media-design.md), recovery and packaged desktop acceptance. Account recovery, Wayland checks, live account isolation, diagnostics and release readiness follow.

[GROV-35](spec/000050-google-documents-design.md) adds local browser links and optional snapshots of owned Docs, Sheets and Slides. [GROV-34](spec/000051-file-managers-design.md) adds optional Nautilus and Dolphin integration on Debian 13. [Issue 83](https://github.com/torfstack/grove/issues/83) extends the optional packages to Ubuntu 24.04, Fedora 45 and Arch Linux.

The [initial verification work](spec/000052-verified-reads-design.md) overlaps small downloads and their metadata checks. [Initial checkpoints](spec/000053-initial-state-design.md) reduce repeated profile serialization during [large-tree downloads](TESTBED.md#initial-read-scaling). [Drive verification after stalls](spec/000054-drive-latency-design.md) reduces repeated metadata reads during slow media transfers. [Anonymous staging](spec/000056-anonymous-download-design.md) reduces durable writes for small initial downloads on supported Linux filesystems. [Combined journal saves](spec/000057-combined-journal-design.md) share one durable update between adjacent ready downloads.

[GROV-56](https://torfstack.atlassian.net/browse/GROV-56) brought all 65 flagged functions within the limits and introduced [direct checks](decisions/0053-maintainability-limits.md). Prioritize upload recovery and desktop service failure tests toward the advisory coverage goals of 85% overall and 90% in the sync engine.

Milestones are ordered proposals; detailed implementation plans come before code.

Linux desktop setup and tray support have landed. [Two-way setup](spec/000021-desktop-direction-design.md) precedes [improved sync visibility](spec/000022-desktop-visibility-design.md). [Desktop controls](spec/000023-desktop-controls-design.md), [conflict review](spec/000024-desktop-conflicts-design.md) and [recent activity](spec/000025-desktop-activity-design.md) are followed by [Linux sync notifications](spec/000026-linux-notifications-design.md), [safe account switching](spec/000029-account-switch-design.md), [bandwidth limits](spec/000030-bandwidth-design.md) and [local Linux packages](spec/000031-linux-install-design.md). The next milestone improves daily use, starting with [desktop navigation](spec/000032-desktop-navigation-design.md), [configured Google sign-in](spec/000033-desktop-google-sign-in-design.md) and [sync diagnostics](spec/000034-sync-diagnostics-design.md). [Simultaneous accounts](spec/000035-multiple-accounts-design.md), [release automation](spec/000036-linux-release-design.md) and [sustained reliability tests](spec/000037-sync-reliability-design.md) are tracked in [GROV-18](https://torfstack.atlassian.net/browse/GROV-18).

PR #30 merged initial download-only [selective folder sync](spec/000016-selective-folder-sync-design.md). It was followed by [Linux desktop setup and status](spec/000017-linux-desktop-design.md), a Wails app backed by the shared engine and systemd user service. Next came [Linux window and tray integration](spec/000018-linux-desktop-tray-design.md).

The download reliability fix in
[spec 000008](spec/000008-download-metadata-version-design.md) is merged through
PR #13 with local and full Linux live verification and clean implementation
reviews. [Spec 000009](spec/000009-linux-daemon-design.md) is implemented and
verified on `feat/linux-daemon`: one-profile periodic sync through `groved`,
a small config file, safe shutdown, and offline status. All seven plan tasks,
full local/live checks, and the independent review's regression fixes are complete.
PR #15 is merged into main at `63de937`.
[Spec 000010](spec/000010-systemd-user-service-design.md) adds a systemd
user-service template and installation instructions, merged in PR #16 at `23c583b`.
Static validation, isolated manager lifecycle checks, actual-daemon invalid-config
rejection, and existing daemon process tests pass. Dedicated-account authenticated
download acceptance through the actual user service passed six times on 2026-10-25–26;
PR #20 merged into main at `7499f6c` on 2026-10-26. Logout/boot/linger behavior
remains untested. The next broad roadmap milestone is native macOS and Windows support;
macOS one-shot sync and the foreground daemon are supported; PR #23 merged at `e326049`.
[approved spec 000011](spec/000011-local-watching-design.md) is implemented following its
[paired plan](implementation-plans/000011-local-watching-plan.md). Deterministic,
native filesystem, and subprocess verification pass. Independent review findings
are fixed, the initial CodeRabbit review found no actionable findings, and all
final integrated-head checks passed. PR #17 merged at `b6f2ad0` on 2026-10-24.
Dedicated-account live watcher acceptance passed on 2026-10-25 in 42.888s,
including independently verified upload in 7.50s, no-op cycles and owned cleanup.
[Spec 000012](spec/000012-remote-change-detection-design.md) implements the next
slice: opt-in account-level Drive hints with unchanged periodic scans. Offline,
process and dedicated-account remote/local live acceptance pass; final checks
and independent review findings are addressed. PR #19 merged into main at
`f6d23b5` on 2026-10-25 after final CI/security checks passed.

The current work prioritizes Linux desktop visibility:
[approved spec 000014](spec/000014-linux-freedesktop-tray-design.md) defines a
Freedesktop tray companion for Waybar and other compatible hosts. The
[paired plan](implementation-plans/000014-linux-freedesktop-tray-plan.md) covers
status, menu behavior, and optional service controls. All six implementation
slices are present; offline/race checks, actual processes, isolated Waybar
acceptance and real disposable-user-service controls pass. Independent review
findings are fixed with regression coverage and fresh checks; a second tray host
remains unverified. PR #21 has since merged. The user approved the separate
macOS foreground-daemon slice in [spec 000013](spec/000013-macos-daemon-design.md);
implementation merged in PR #23. The optional macOS LaunchAgent and menu-bar companion is implemented in PR #25 under [spec 000015](spec/000015-macos-desktop-design.md) and its [plan](implementation-plans/000015-macos-desktop-plan.md). The closed PR #22 was used as a reference. [Native macOS checks](TESTBED.md#manual-macos-checks) run locally. Interactive desktop and login acceptance remain outstanding.

[Two-way sync for selected folders](spec/000027-selected-writes-design.md) extends editable selection to uploads and explicit deletion review. [Profile ignore patterns](spec/000028-ignore-patterns-design.md) refine that selection for both directions.

1. **Development foundation and testbed**: establish project records, design
   authentication and fixture interfaces, and implement authenticated access plus
   repeatable fixture seeding and verification.
2. **Initial download sync** (implemented; macOS live acceptance passed): download a selected fixture tree into a disposable
   local directory and verify content against the manifest. Exact safe names, empty initial destinations, and resumable profiles are
   defined in spec 000002. Prove the live fixture workflow before expanding scope.
3. **Incremental and two-way sync**: persist state, handle remote and local
   changes, and test conflicts, deletion semantics, retries, and interruption
   recovery before using valuable data. The completed slice is approved in
   [spec 000003](spec/000003-incremental-download-design.md): incremental downloads
   with local-change detection, remote additions/updates/moves, and focused
   refactoring. It is merged into main with offline verification and macOS
   incremental live acceptance. Explicit local uploads and conflict policy in
   [spec 000004](spec/000004-local-upload-design.md) are implemented with preflight
   revision checks, durable conflict candidates, CLI controls, and macOS live
   acceptance. Operator reconciliation merged in PR #8 at `24e2ebb`, following
   approved [spec 000005](spec/000005-operator-reconciliation-design.md): offline inspection,
   recovery-only retry, and verified stage export. Local offline/race verification
   passes; independent review findings were fixed and verified. Multiple preserved
   conflict candidates from [spec 000006](spec/000006-multiple-conflict-candidates-design.md)
   merged in PR #9 at `855f3c3`; force-abandon and automatic content merging remain
   deferred. Local deletion propagation from
   [spec 000007](spec/000007-deletion-propagation-design.md) merged in PR #10 at
   `8123f12`. Periodic scheduling is implemented in spec 000009; opt-in local watching is implemented in spec 000011.
4. **Linux daemon**: the first implemented slice is spec 000009: a foreground
   process periodically syncing one existing profile through the shared engine,
   with lifetime exclusion, cancellation, and offline status. Opt-in local
   watching is implemented in spec 000011; opt-in remote change hints follow
   spec 000012. Further polling optimizations remain separate work. Systemd user-service integration
   is implemented in spec 000010 with manual installation instructions.
5. **Windows and macOS**: native lifecycle integration and platform-specific
   filesystem and credential behavior, backed by tests on each platform.

Completion means demonstrated behavior and appropriate verification, not merely
the presence of commands or files.
