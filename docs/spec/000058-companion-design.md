# Grove Companion for Linux

The Wails shell embeds the [Svelte and TypeScript frontend](../decisions/0064-companion-frontend.md).

Design direction approved on 2026-12-31. The compact Companion prioritizes
one account. See [the decision](../decisions/0062-companion.md) and
[Phase 1 plan](../implementation-plans/000058-companion-plan.md).
Later phases and trial limits remain proposals. See the [Linux guide](../DESKTOP.md)
for features available today.

## Approaches

The Companion answers “Did my file sync?” and opens the local folder in
one click. It gives detailed settings and older activity their own screens.
A larger workspace could show both accounts side by side, at the cost of
space and more opportunities to act on the wrong account. Retain the
[separate account windows](../decisions/0035-multiple-accounts.md).
A file inspector explains a single item particularly well, but depends on
optional file manager packages. Add it as a route into the Companion.

## Everyday window

Use the existing Wails window and paired pines, the
[Landscape presentation](000059-landscape-design.md), system typography
and a single column. Aim for 460 × 560 logical
pixels. Keep the primary action visible at 420 × 440 and allow vertical
scrolling and a wider window for reviews. Let Home and Settings expand
to 800 logical pixels of content. Keep the Home banner and controls
aligned with the outer edges of its header. Preserve dark mode, keyboard
operation, reduced motion, readable long paths and focus during refresh.

| Area | Healthy example | Interaction |
| --- | --- | --- |
| Header | Grove · Settings | Account identity appears here when two accounts are configured |
| Status | Synced 2 min ago · Next check in 3 min | Open the last attempt and exact timestamps |
| My Drive | ~/Grove/My Drive · Two-way | Open the verified destination in the file manager |
| Shared with me | Online only | Browse shared items once supported |
| Recent changes | Proposal.pdf · Uploaded · 2 min ago | Show the item’s details or open full Activity |
| Footer | Sync now · Pause sync | Show queued, running, pausing and paused states |

Show the three newest visible [activity records](000025-desktop-activity-design.md).
Distinguish no recorded changes from unavailable history. Never use activity
as proof of success. Keep full filtering, attempt counts, diagnostics and
account controls reachable. Hide unimplemented actions.

Keep the [status evidence rules](000032-desktop-navigation-design.md).
Use “Synced” only for a verified running service with a successful completed
attempt and no unresolved work. Display stale, unknown or stopped service
states explicitly. Show pending counts only after planning. When action is
needed, replace the landscape with the highest priority issue and its next
safe action. Keep other issues reachable. A pending recovery takes precedence
over conflict resolution. A blocked shared item must not mask My Drive status.

## First run

1. Choose download only by default or two-way. Explain local edits and the
   scope of the Google grant before opening the browser. Preserve the client
   file fallback and [sign-in safeguards](000033-desktop-google-sign-in-design.md).
2. Show the connected identity, an expandable My Drive tree with parent
   selection and partial indicators, an explicit whole-drive choice and the
   option to use a subfolder as root. Start with nothing selected. Choose an
   empty local folder using the native picker. Show estimated bytes, available
   space and reserve on that disk. Keep shared items out of this selection.
3. Review scope, direction, location, download estimate and start at login
   (on by default). Disclose deletion consequences for two-way. Allow Back
   without starting work. A direction change requires the appropriate grant.

Block the first download if the selection cannot fit above the reserve.
Offer a smaller selection or a different empty destination. Require a complete
estimate or an approved upper bound before starting. If available space drops
midway, retain completed work, show the shortfall and offer retry after freeing
space. Never treat a partial download as completed setup.

Start only after confirmation and fresh validation. Show scan progress as
indeterminate until measurable. Keep the window open through first download,
offer retry after interruption and hold uploads until population completes.
Once the service is verified, offer Open folder and explain background sync.

## Settings

Use a summary list with current values and a Back action. Keep stable
navigation when the service stops. Disable unsafe edits with a reason.

| Section | Behavior |
| --- | --- |
| Account | Show identity and destination. Keep renewal, add account, switch and confirmed disconnect distinct. |
| My Drive | Preview folder changes, retained local copies and pending downloads. Review direction separately and renew consent if needed. |
| Storage and shared files | Show disk reserve, default limits for new shares and per-folder overrides. Never silently change existing shares. |
| Schedule and startup | Show common intervals plus custom seconds. Use separate, immediately saved checkboxes for start at login and two-way file watching. Explain when watching triggers a scan. |
| Bandwidth | Keep separate upload and download limits with explicit Unlimited and a single Save. |
| Activity and exclusions | Toggle routine checks for unchanged files and metadata-only changes. Preview affected paths before saving ignore rules. |
| Help and diagnostics | Show service status, last result, next check and local redacted diagnostics. |

Retain the existing one-change-at-a-time contract. An immediate control shows
pending state until acknowledged. Keep controls in place during preference
saves. Announce saving immediately. After 300 ms, show a spinner and
**Saving…** beside Grove. Confirm success with a checkmark and **Saved**
for 1.6 seconds, including for quick saves. Keep sign-in guidance visible
when enabling two-way sync.

Show routine loading in the header and account checks beside the Account
label. When another operation holds the credential lock, retry opening
Account for up to two seconds. Stop on cancellation or connection changes.
If the lock stays busy, leave the current page open and suggest trying again.
Keep disconnect and reset checks separate. Respect reduced motion and
announce progress to screen readers.
Keep feedback within the existing header or row height.
On failure restore the verified value and
show the reason. Cancel discards drafts. Recheck account, scope and service
before applying changes. A stopped service still allows inspection and repair.

## Review and recovery

Compare available local and Drive versions by side, time and size. Stack them
on narrow windows and allow multiple revisions. Never preselect the newest.
Respect unavailable choices. A separate confirmation names the exact copy
being replaced, including any overwrite of the current Drive version. For a
local deletion, list every affected path before restoring or moving to Drive
Trash. Explain that other changes may sync. Focus Cancel initially.

Preserve [version rechecks and recovery](000024-desktop-conflicts-design.md).
Cancel records nothing. A changed candidate requires fresh review. For an
uncertain upload, explain that the operation may have succeeded, ask the user
to leave files in place and offer Recover and sync when allowed. An interrupted
restore must finish downloading before uploads resume. A recovery result alone
cannot establish that a transfer succeeded. Defer Keep both and content previews.

## Tray and file manager

Use existing tray states and a native menu with concise text. Offer Open
Grove, Open folder, Pause or Resume, Sync now, Settings and Quit Grove when
applicable. Show “Pausing after this sync” until the current attempt finishes.
Clarify that quitting leaves background sync in its current state. Preserve
[tray independence](000018-linux-desktop-tray-design.md) and window access
without a tray host. Keep filenames out of tray text and notifications.

From recent activity or the optional [file manager integrations](000051-file-managers-design.md),
answer “Why hasn’t this synced?” with evidence such as a matching exclusion,
an unselected folder, a conflict or an unverified result. Distinguish observed
local state from confirmed Drive state. Revalidate account and path on action.
Offer a route to the relevant setting or review. Never promise a file-only
sync when the operation covers the account.

## Storage and shared items

Treat [Shared with me](https://developers.google.com/workspace/drive/api/guides/ref-search-terms)
as a metadata browser. Show owner when known and distinguish edit access
from [download capability](https://developers.google.com/workspace/drive/api/reference/rest/v3/files).
Sharing alone never downloads contents. Keep restricted items and Google
documents online in this collection. Defer organization Shared drives,
shortcut traversal and writing to other people’s files.

For Keep offline, preview the selected binary file or folder, destination,
eligible bytes, unavailable items, future additions and limits. Use a separate,
registered sibling of My Drive, suggested as ~/Grove/Shared with me. Never
nest shared copies in a writable sync root. Preserve existing My Drive paths.
Reject overlapping selections and ambiguous destination names before writing.
Bind selections to account and Drive identity, never just display names.

Proposed trial defaults are 5 GB of free space per disk, a 5 GB budget per
new shared folder and approval above 500 MB per shared file. My Drive also
respects the disk reserve. Check available bytes before and during transfers,
including concurrent reservations and temporary files. Revalidate versions
and permissions before publication. A per-file approval cannot override disk
or folder limits. Hold unknown sizes until explicitly bounded and approved.
Never evict files automatically. Keep oversized additions online, explain the
limit and let unrelated eligible work continue. Remember a dismissal for that
item version. Show blocked items separately from completed transfers.

For the first download, require the entire requested offline selection to
fit its budget. Offer narrower selection or an explicit limit change. Count
logical file sizes within the selected local tree, including edited, retained
and locally added files. Reserve space for planned additions and growth.
Temporary staging also consumes disk headroom. Once offline, hold additions
that exceed the remaining budget without displacing existing files. Copies
outside an active selection still consume disk space.

For the first shared release, download updates only. Preserve local edits
and ask before replacing them. If a previously downloaded path disappears
locally, pause updates for that path. Offer Restore here or Stop keeping
offline. Leave any moved copy alone. Never infer a remote deletion request
or silently repopulate the missing path.

Stop updating an inaccessible share, preserve
local copies, and distinguish unavailability from confirmed permission loss.
Stopping offline use also leaves local files intact. Never infer deletion from
missing entries. Keep the owned-file engine checks intact. Require separate
review of shared identity, budgets, interruption recovery and permission
changes before enabling shared downloads.

## Proposed delivery order and acceptance

| Stage | Demonstrate before progressing |
| --- | --- |
| 1. Companion and Settings | Existing capabilities only. Open the folder in one action, find a recent upload, handle stopped services and preserve all current settings and account isolation. |
| 2. Review and tray | Cancel a conflict with no write, reject stale versions, recover an ambiguous upload and pause mid-transfer. Verify quitting, host loss and reopening with the daemon running independently. |
| 3. First run and storage | Test whole-drive and nested picks, insufficient space, changing disk availability, simultaneous transfers and interrupted setup. No transfer before consent. |
| 4. File explanations | Verify exclusions, pending work, stale observations and wrong-account actions with synthetic data in Nautilus and Dolphin. |
| 5. Shared browsing and offline copies | Prove zero media requests on discovery. Test a 200 GB addition, unknown sizes, duplicate names, local edits, revoked permissions and partial listings without unintended uploads or deletion. |

Use isolated fixtures throughout. Check the actual Linux window at narrow and
default sizes, light and dark themes, keyboard-only navigation, text scaling
and reduced motion. Verify native menu behavior with and without a compatible
host. Browser studies illustrate interaction only. Live acceptance requires
explicitly enabled dedicated test profiles and fixture-owned data.
