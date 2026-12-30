# Grove

A Google Drive sync client written in Go. Linux is the first supported
platform; macOS supports foreground operation and Windows is planned.

The `grove` CLI performs individual operations such as authentication, sync, and
status. The Linux and macOS `groved` daemon schedules the same shared sync engine.
`grove-tray` displays offline status in compatible Freedesktop trays, including
Waybar, with optional validated systemd user-service controls.
Authentication, disposable fixture tooling, incremental downloads, explicit
two-way uploads, safe deletion propagation, conflict controls, and upload
recovery commands, periodic scheduling, opt-in local watching, and offline daemon/profile status are
implemented.

On Debian 13, Ubuntu 24.04, Fedora 45 and Arch Linux, optional [Nautilus and Dolphin add-ons](contrib/filemanagers/README.md) show sync emblems and account actions on local files.

Development tools are pinned in [mise.toml](mise.toml). Install them with
`mise install`.

Build and test:

```sh
mise run build
mise run test
mise run test-race
mise run vet
mise run lint
mise run metrics
mise run coverage
```

Formatting uses `mise run fmt` (gofmt). The pinned golangci-lint checks formatting,
unchecked errors, suspicious code, unused code, and ineffective assignments.
Its explicit rule set in `.golangci.yml` includes tests and protects engine import boundaries.
Lint also runs actionlint, ShellCheck and ESLint. The first run installs locked
JavaScript tools with npm. The metrics tasks check production limits and indirect engine imports. They also report file sizes, method counts and package dependencies.
Coverage reports statement totals by package and changes in CI. For Linux with native
Wails dependencies, see the [desktop checks and coverage commands](docs/CODING.md#coverage-and-maintainability).

See the [test command table](docs/TESTBED.md#test-commands) for opt-in desktop,
service, reliability, package and live Drive checks.

Run [`mise run test-login-reboot`](docs/TESTBED.md#graphical-login-and-reboot)
on Linux x86-64 with Docker to verify startup in a disposable Debian VM.
Only the guest reboots. The test uses committed sources and synthetic Drive
data. It requires no Google account or host graphical session.

Run [`mise run bench`](docs/TESTBED.md#offline-sync-benchmarks) to compare
initial, idle and one-file sync on flat and nested trees of 1,000 files.
Benchmarks are offline and excluded from routine CI.

Run [`mise run test-ci`](docs/decisions/0039-workflow-tests.md) on Linux with
Python 3 and PyYAML to test workflow job selection locally. The suite runs
repository code directly on the host. Use a trusted checkout.

GitHub Actions runs lint/formatting checks, offline tests, race tests and a
Linux build for pull requests and pushes to `main`, skipping code checks
for Markdown-only changes. It uses the versions in `mise.toml`. Live
Drive tests are separate. Offline Linux tray tests also require
`dbus-daemon` and run on private session buses.

CodeQL analyzes Go and Actions workflows on PRs, main pushes, and a weekly schedule.
Dependency review rejects newly introduced known high or critical vulnerabilities.
Dependabot checks Go modules and Actions weekly, grouping minor/patch updates and
limiting routine PRs to three per ecosystem. These Dependabot schedules become
active when the configuration reaches `main`.

GitHub secret scanning and push protection are enabled. Grove uses [Codex GitHub reviews](https://learn.chatgpt.com/docs/third-party/github)
for ready pull requests targeting `main`. See [review policy](docs/decisions/0021-codex-reviews.md).

Authenticate with a Google Desktop app client JSON:

```sh
./bin/grove auth --client-secret ~/google_client_secret.json
```

This opens the system browser and requests read-only Drive access. To allow
fixture creation and future two-way operations, explicitly request write access:

```sh
./bin/grove auth --client-secret ~/google_client_secret.json --access read-write
```

The command also prints a URL you can open manually on the same machine if browser
launch fails. It waits up to five minutes; Ctrl-C cancels. Use the dedicated test
account for development.

### Credential storage

New Linux desktop connections and default CLI sign-ins use the desktop’s
Secret Service. Install a provider such as GNOME Keyring or KWallet 6 with
Secret Service enabled. Create a default wallet and arrange for it to unlock
at login. Start Grove in the same user session. On macOS, build with cgo and
the Apple SDK for Keychain access. Unlock the login keychain and allow the
installed Grove executables access if needed.

The default credential reference is `$XDG_CONFIG_HOME/grove/token.json`
(or `~/.config/grove/token.json`) on Linux and
`~/Library/Application Support/grove/token.json` on macOS. Leave it and
the client JSON in place. A reference contains no tokens. Use
`grove auth --native --token-file PATH --client-secret CLIENT` to choose
a separate reference. Pass that same path to sync commands. A copied or
moved reference cannot retrieve the original credential.

On a headless machine or a macOS build without cgo, explicitly use
`grove auth --token-file PATH --client-secret CLIENT` with a fresh path.
This stores reusable tokens in a private **plaintext** file. Keep it outside
Git and synced directories. An existing native reference stays native.
Existing file profiles remain file-backed. Use a new path for native setup.

If sync starts before unlock, unlock the wallet and retry sync or wait for
the next cycle. Check the user session bus and provider if unavailable.
Grove never silently falls back to files. If a first sign-in was interrupted,
retry at the same path. For a lost item, repeat CLI sign-in or disconnect
the desktop connection and set up again. Finish any interrupted disconnect
after unlocking. Keep local data until the new connection is verified.
Only one command at a time may use a credential.

Google External apps in Testing mode issue Drive refresh tokens that expire after
seven days; rerun auth when needed. Windows auth is not implemented yet.

Start with [project status](docs/STATUS.md), [product scope](docs/PRODUCT.md),
[architecture](docs/ARCHITECTURE.md), and [roadmap](docs/ROADMAP.md).
The [Drive testbed](docs/TESTBED.md) describes live testing.

## Download sync

Download an account-owned My Drive folder into an absent or empty directory.
Its parent directory must already exist:

```sh
./bin/grove sync \
  --profile-dir "$HOME/.local/state/grove/my-initial-profile" \
  --remote-root "$GROVE_REMOTE_ROOT" \
  --local-dir "$HOME/grove-download" \
  --token-file "$HOME/.config/grove/token.json"
```

Set `GROVE_REMOTE_ROOT` locally to the selected folder ID. Keep profiles outside
Git and separate from the destination and token. The profile binds those paths
and the remote root; use the same arguments to resume or repeat a run. New files are
verified and published without replacing existing files. Tracked unchanged files
can be replaced by verified remote updates. An unchanged second run
rehashes local files and reads remote metadata, without downloading media again.

### Google Docs, Sheets and Slides

Open the HTML shortcuts in **Grove Documents** inside your sync destination. They use your browser's signed-in Google account. Grove creates them for owned documents in the selected folders. Keep the folder and its hidden marker in place. Its contents stay local, including when two-way sync is enabled.

After the first sync, choose a format with the same profile arguments. For example, to keep Office copies alongside the shortcuts, run

```sh
./bin/grove config set documents office \
  --profile-dir "$HOME/.local/state/grove/my-initial-profile" \
  --remote-root "$GROVE_REMOTE_ROOT" \
  --local-dir "$HOME/grove-download" \
  --token-file "$HOME/.config/grove/token.json"
```

| Setting | Next sync |
| --- | --- |
| `links` (default) | Browser shortcuts only |
| `pdf` | Shortcuts and PDF copies |
| `office` | Shortcuts and DOCX, XLSX or PPTX copies |

The CLI and daemon share this setting. Each new Drive version gets a separate copy. Grove leaves local edits in place and regenerates missing current copies. Move an edited shortcut aside to restore the original. If an export fails, use the shortcut or switch back to `links`. The [Drive export API](https://developers.google.com/workspace/drive/api/reference/rest/v3/files/export) limits exports to 10 MB.

Old copies and links remain after renames, exclusions or removal. Clean them up manually. Moving a copy into an ordinary synced folder makes it eligible for upload. A remote root item named `Grove Documents` or an occupied local folder of that name without the marker blocks sync. Grove also refuses to trash a folder containing a Google document.

### Ordinary files and folders

Grove rejects other Google-native files, Drive shortcuts, duplicate sibling names, third-party-owned content, shared
drives, symlinks, and incompatible names. After initial population, the same command downloads remote additions and updates
and follows safe file/folder renames and moves. Local edits, unexpected local
entries, remote removals, type changes, occupied move targets, and cyclic
rearrangements stop preflight and preserve content. A missing tracked path still
stops the default download-only path. On a populated whole-root profile,
`sync --two-way` treats missing tracked files and folders as deletion intent and
moves unchanged remote items to Drive Trash. It verifies a deleted folder's full
tracked subtree and trashes the topmost folder once. Changed or expanded remote
subtrees stay in Drive and become explicit deletion conflicts. Use
`conflicts show <id>` and then `conflicts resolve <id> --keep local|cloud` to
choose whether to trash the reviewed remote tree or restore it locally. Configured
automatic conflict policies do not choose for deletion conflicts. Trash is
reversible in Drive; Grove never permanently deletes data. The sync summary's
`Trashed` count includes descendants moved with a folder. Interrupted
transfers restart from zero; completed progress is retained.

If cloud-side deletion conflict restoration is interrupted, resume with
`sync` without `--two-way`. The profile stays incomplete until restoration
finishes; other pending conflicts can still be inspected and explicitly resolved.

The private `<profile-dir>/state.json` stores remote identities/versions, local
SHA-256 hashes, and recovery intent. Every run rehashes local files; timestamps
are not the baseline. Existing version-1 profiles recover pending initial work
before atomically upgrading to version 2. Explicit two-way sync records the
additional revision and conflict metadata in version 3. Older binaries cannot
read upgraded profiles; keep their state rather than deleting it to downgrade.

Replacement retains old bytes at a journal-owned backup path until the new
baseline is durable. A target can briefly be absent between backup and publication;
recovery finishes the operation or stops on unexpected content. Moves require
native no-replace rename support on the destination filesystem (Linux and macOS
boundaries are implemented). Capability/name preflight occurs before tracked
mutations. Locks exclude other Grove writers; arbitrary concurrent edits by other
applications remain outside that guarantee. Drive traversal is not a transactional
whole-account snapshot.

Profiles and destinations are exclusively locked. Filesystem leases and shared
ancestor locks also exclude aliases and nested writers across registry locations.
A private lock file is retained beside each destination. Overlapping destinations are
registered in `$XDG_STATE_HOME/grove/destinations` (default
`~/.local/state/grove/destinations`). Registrations retain profile ownership;
there is no reset command yet. Keep the profile and registry records together
rather than deleting them to bypass a conflict.

## Ignore patterns

After setup, open **Settings → Exclusions → Edit ignore patterns**. Enter one pattern per
line, select **Preview matches**, check the relative paths found locally
and on Drive, then **Save patterns**. Each matching directory represents
its entire subtree. The preview only covers the current folder selection.
Edit and preview again to change rules. Clear the editor to remove them.

Grove stores rules per profile and applies them to downloads and uploads.
It uses this case-sensitive subset of Git ignore syntax.

| Pattern | What it skips |
| --- | --- |
| `*.tmp` | Names ending in .tmp at any depth |
| `cache/` | Directories named cache and their contents |
| `/build/` | The build directory directly under the sync root |
| `src/file?.log` | One character between file and .log under src |
| `src/**/out/` | Output directories named out anywhere under src |

A leading slash or a slash between components anchors a rule at the
profile root. A single star stays within a component. Use a double star
as a whole component to cross directories. Blank lines, surrounding
whitespace and lines starting with # are ignored. Negation, bracket
expressions, escaping, empty components and dot or parent components are
unsupported. Use up to 128 patterns of 512 bytes each and 16 KiB total.
A rule cannot hide a selected folder or its ancestors.

Saving rules preserves existing files on both sides. With active rules,
missing tracked files require deletion review. Restore missing folders
before syncing to protect ignored descendants. Removing a rule requires a
download-only check before uploads resume. The daemon does this automatically.
If local edits or additions block reconciliation, preserve them elsewhere
and resolve the differences before retrying.

## Restore Google access on Linux

For a configured desktop with an active service, open **Account → Sign in again**.
Use the original Google account. Keep the original desktop client file in place.
Grove verifies the account before saving the grant. If sync is busy, wait for
the current attempt to finish. Choose **Sync now** or wait for the next run.
A paused account stays paused. Earlier pre-release profiles without a saved
My Drive identity cannot use this action.

## Two-way sync and conflict recovery

Choose subfolders during the initial download with repeated `--include-folder`
flags or change them with `grove select-folders`. After adding folders or
returning to the entire root, run a download without `--two-way` first.
The daemon does this automatically. Save local edits elsewhere if they
block reconciliation. Excluded files stay on disk and keep their baseline.

In selected-folder mode, only descendants of selected folders can upload.
A local move into the selection counts as an addition. A missing tracked
item may have moved out, so Grove requires explicit deletion review even
when Drive is unchanged. Choose cloud to restore it or local to move the
reviewed Drive item to Trash. Restore a missing selected folder or deselect
it. Tracked Drive moves and removals block sync until reconciled.

On a populated profile, `sync --two-way` explicitly enables local additions,
content uploads, and safe local deletion propagation using read-write
authorization. Conflict controls are available
through `config set conflict-policy ask|keep-local|keep-cloud`,
`conflicts list`, `conflicts show <id>`, and
`conflicts resolve <id> --keep local|cloud`. Use `conflicts show` to see the local
candidate at ordinal 0 and cloud candidate ordinals, sizes, and known timestamps.
Select a particular cloud revision with `conflicts resolve <id> --candidate 2`;
local selection remains `--keep local`. Multi-candidate conflicts require
explicit selection even when the profile has an automatic conflict policy. Each
command uses the same profile binding flags as sync. Uploads preserve revisions
because Drive does not enforce conditional writes; permanent pins consume its
per-file quota.

If an upload is interrupted, inspect the recorded transaction offline:

```sh
./bin/grove recovery inspect \
  --profile-dir "$GROVE_PROFILE_DIR" --remote-root "$GROVE_REMOTE_ROOT" \
  --local-dir "$GROVE_LOCAL_DIR" --token-file "$GROVE_TOKEN_FILE"
```

The report shows the recorded operation, phase, verified stage availability,
competitor count, and next actions. It does not contact Drive or establish the
current remote outcome. Retry just that transaction with read-write access:

```sh
./bin/grove recovery retry \
  --profile-dir "$GROVE_PROFILE_DIR" --remote-root "$GROVE_REMOTE_ROOT" \
  --local-dir "$GROVE_LOCAL_DIR" --token-file "$GROVE_TOKEN_FILE"
```

Retry can finish recording proven success, preserve a competing revision as a
pending conflict, or finish owned cleanup. It does not start other sync work,
send file content, create objects, or apply the profile's conflict policy. A
`conflict-pending` outcome requires explicit conflict resolution afterward.
Download/move/replace/trash recovery remains with the normal `sync` command.

To retrieve an available verified snapshot without changing the transaction:

```sh
./bin/grove recovery export --candidate local --output "$GROVE_EXPORT_FILE" \
  --profile-dir "$GROVE_PROFILE_DIR" --remote-root "$GROVE_REMOTE_ROOT" \
  --local-dir "$GROVE_LOCAL_DIR" --token-file "$GROVE_TOKEN_FILE"
```

Set these placeholders locally to the existing binding and a new output file.
The output parent must already exist, outside profiles, the destination registry,
and registered sync destinations. Export is an offline copy with mode 0600;
existing output files are never replaced. `--candidate cloud` requires a fully
verified cloud capture. Partial captures and folder creates have no exportable
bytes. Export of ordinary conflict records is outside this command's scope.
After a publication error, an output file may exist; inspect it before choosing
another output path. A crash can leave a private partial temporary export.

An unchanged remote head or missing allocated create ID cannot prove that an
uncertain request has settled. Such profiles may remain blocked indefinitely;
export retrieves verified bytes but does not permit safely resetting the profile.
Multiple recorded competitors remain preserved and blocked until every candidate
is captured. Once the conflict is published, choose a cloud ordinal explicitly.
Resolved revisions remain pinned because Drive does not allow reclaiming those
pins after they become non-head. Keep journals, stages and registry records rather
than deleting them to force progress.

## Live fixture test

Use only the dedicated disposable Google account. Authenticate once locally:

```sh
mise run build
./bin/grove auth \
  --client-secret "$HOME/google_client_secret.json" \
  --access read-write \
  --token-file "$HOME/.config/grove-test/token.json"

GROVE_LIVE_TEST=1 \
GROVE_TEST_TOKEN_FILE="$HOME/.config/grove-test/token.json" \
GROVE_TEST_RUNS_DIR="$HOME/.local/state/grove-test/runs" \
  mise run test-live
```

The explicitly enabled suite seeds a fresh remote folder, inspects it, downloads
and independently verifies its content, repeats with zero media transfers, and
trashes only each run's owned fixture objects. The incremental scenario also applies
owned remote additions, content updates, and file/folder moves before independently
verifying a second sync and its no-op repeat. Tokens and generated IDs remain
in private records outside Git. Successful runs retain local records; failed
runs also retain remote data for inspection. No token needs to be pasted into
chat or added to CI. Default tests never load live credentials.

Both paths must be outside every ancestor directory containing a `.git` entry.
If your home contains `.git` solely for global hooks, the conservative guard also
rejects these example paths. Use private paths outside that directory instead.

For a retained run, use its reported directory:

```sh
./bin/grove fixture inspect --run-dir "$GROVE_FIXTURE_RUN_DIR" \
  --token-file "$HOME/.config/grove-test/token.json"
./bin/grove fixture cleanup --run-dir "$GROVE_FIXTURE_RUN_DIR" \
  --token-file "$HOME/.config/grove-test/token.json"
```

You can also seed manually with `fixture seed --manifest
 testdata/fixtures/baseline/manifest.json --run-dir PATH --token-file PATH`, and
verify downloaded content with `fixture verify --manifest
 testdata/fixtures/baseline/manifest.json --local-dir PATH`. See command help for
required flags. Cleanup refuses unrecorded descendants or changed ownership.

## Periodic sync on Linux and macOS

Build with `mise run build`. Initialize a profile with `grove sync` first; the
daemon uses that profile's saved remote root, destination, and token binding.
Save a private JSON file outside Git and the synced destination, using absolute
paths (replace the example profile path):

```json
{
  "version": 1,
  "profile_dir": "/home/you/.local/state/grove/profiles/example",
  "mode": "download",
  "interval": "5m",
  "watch_local": false
}
```

```sh
chmod 600 /absolute/path/daemon.json
./bin/groved --config /absolute/path/daemon.json
# In another terminal:
./bin/grove status --profile-dir /absolute/path/profile
./bin/grove status --profile-dir /absolute/path/profile --json
```

`groved` stays in the foreground. Ctrl-C or SIGTERM cancels active work, waits
for cleanup, and releases ownership. It attempts sync immediately, then waits
the full interval after each attempt finishes when watching is disabled. Omit `interval` for five minutes;
the minimum is one second. Restart to apply config changes. `mode` is required:
`download` permits remote downloads; `two-way` explicitly enables the existing
upload and deletion behavior and requires a fully populated profile.

Set `watch_local` to `true` to react to local changes as well as periodic scans.
Watching is Linux-only and requires an existing destination directory and `/proc/self/fd`; macOS rejects this option when enabled.
Changes wait for one quiet second, capped at five seconds from the first hint;
changes during sync request one follow-up. Grove's own writes can cause a no-op
follow-up, but unchanged scans settle back to waiting. Event-driven attempts do
not postpone periodic remote scans. Busy/failed attempts restrict event retries
for one interval; conflicts and uncertain writes retain their operator workflow.
Download mode still rejects unsupported local changes; watching does not enable
uploads. Root replacement, watch limits, permission failures, or unrecoverable
watch coverage errors stop the daemon visibly. Restart after addressing the cause.
Native events are best effort, particularly on network/unsupported filesystems;
periodic full scans remain necessary. Overflow repairs coverage and requests a
full sync without authorizing deletions from missing events.

Add `"remote_poll_interval": "30s"` to the daemon JSON to check Drive's changes
feed between full scans. Omit it to disable remote polling; the minimum is ten
seconds. It works with either mode and with or without local watching. Restart
to apply the setting. Any My Drive change can request a normal sync, including
changes outside this profile or Grove's own writes, so occasional extra no-op
runs are expected. Full periodic scans continue unchanged.

Remote checks use read-only authorization and serialize with this daemon's sync
work, including cleanup, so they do not compete for its own token/profile lease.
A check has a ten-second context budget; a sync may wait for an already active
check to finish. Other processes retain normal token/profile exclusion. Polling
cursors live only in memory; initialization requests a full sync after the cursor
is captured. Authentication, busy, network, and feed errors retry at the remote
interval and appear in historical status; periodic sync still runs. If the
provider rejects a cursor repeatedly, restart the daemon to obtain a new one.
Genuine session/lease cleanup failures stop visibly for inspection.

Feed notifications never apply operations directly. Missing or incomplete
notifications never authorize deletion. Remote removals keep the engine's
existing preflight/conflict behavior and preserve local data. Status reports the
configured interval and last completed remote-check outcome, not current health;
`next_attempt_at` continues to describe a normal sync, not a cheap feed check.

Status observes the lifetime lock independently of its **last recorded** phase,
result, and schedule. History may be stale after a crash. The recorded `watch_local` flag is
configuration history, not a watcher-health check; `next_attempt_at` is the
earliest currently scheduled deadline and may change with local events. A busy profile has no
available summary. Status requires no credentials or network access. Another
daemon for the profile is rejected; manual commands and other profiles sharing
a token retain their normal per-attempt exclusion.

Conflicts, expired authentication, and uncertain writes retain the engine's
existing safety rules. Inspect status and the existing conflict/recovery commands;
stop the daemon before making operator repairs, reauthenticate when necessary,
and restart. Event retries wait a full interval after busy or failed attempts; periodic
reconciliation keeps its existing deadline. The daemon
does not resolve conflicts implicitly. Ownership/record/cleanup failures stop
it with a nonzero exit. A [systemd user-service template and installation
guide](contrib/systemd/README.md) supports background operation of existing
profiles on Linux. General CLI configuration reload and macOS background installation remain future work.


## Linux desktop setup and status

For a stable installation outside the checkout, [build a native package](contrib/linux/README.md) on Debian, Ubuntu, Fedora or Arch.

For development, build the app on Linux with GTK4, WebKitGTK 6.0, pkg-config, and a C
compiler. Run it from a graphical session with a systemd user manager.

```sh
mise run build-desktop
./bin/grove-desktop
```

Keep `grove-desktop` and `groved` in the same directory. To set up sync,
choose download-only (default) or two-way sync. On a configured build,
choose **Sign in with Google** and approve access in your browser.
Return to Grove to select a Drive root, folder scope and empty local destination.

Unconfigured builds ask for a Google Desktop app OAuth client JSON.
Developers can use **Advanced sign-in options** on configured builds
or set an absolute path before launching a new desktop process.

```sh
GROVE_GOOGLE_CLIENT_FILE="$HOME/google_client_secret.json" ./bin/grove-desktop
```

See [package configuration](contrib/linux/README.md#configure-google-sign-in)
for client ownership and release prerequisites.

Two-way requires read-write access and supports either scope. Keep
Grove open for the initial download. Retry setup after interruption. Only
after population completes can the daemon upload local changes. Reconnect before setup to change direction.

Use **Status**, **Activity**, **Settings** and **Account** to move between
desktop views. **Status** puts pause, resume and manual sync beside the
current state. When something needs attention, look below the summary for
the relevant recovery or review action. The dashboard shows pending file
counts during planned daemon transfers,
the last attempt and next scheduled check, and relative paths for recovery
and up to five conflicts when the profile is available. Counts include the
current file. A file added after scanning may appear on the next check.
If you supplied your own client file, keep it in place for token refresh.

Open **Activity** to filter file operations by direction and outcome.
Grove stores up to 160 operations and 40 recent unchanged-file checks in
the desktop profile’s private `activity.json`. Recording starts with the
updated desktop and daemon. Interrupted entries have no confirmed result.
A successful recovery can mean cleanup alone. Check the main status view
for errors that happened before any file operation began.

Open **Review conflicts** to see all affected paths and choose a local or
Drive version. For local deletions, check every affected Drive item before
confirming a move to Trash. Selecting an older Drive version can replace the
current Drive file. **Cancel** leaves the choice unrecorded. **Confirm and
sync** can also apply other pending changes. Resume two-way sync before
confirming. If a cloud restore is interrupted, use **Resume download** to
finish restoring files before uploads continue.

With a new desktop profile and the service running, open **Settings** to
change the interval in seconds, start at login, direction or folder selection.
Save each change separately. For uploads, finish a download and grant write access. Returning to download only keeps the Google
grant. Deselected folders remain on disk.

In **Settings → Bandwidth limits**, set separate upload and download
limits in KiB/s (1 KiB = 1,024 bytes). Both start unlimited. Clear
**Unlimited** for a direction and enter a whole number from 1 to 1,048,576.
Choose **Save limits** to apply both settings. Limits survive restarts.
During transfers Grove checks for changes about once per second.

Each direction shares its limit across desktop profile file transfers,
including revision content, retries and recovery. Brief bursts are possible.
Metadata, HTTP overhead, standalone commands and the initial two-way setup
download before the desktop service is configured are outside these limits.
Pause still lets the current attempt finish. Raise the limit or choose
**Unlimited** if a large transfer is delaying the pause.

Use **Pause sync**, **Resume sync** or **Sync now** in the window or integrated
tray. Pausing lets the current attempt finish and persists across restarts.
Resume checks for changes immediately. Sync now queues one request, even
with repeated clicks. The daemon checks for requests every second while idle
and restarts the normal interval after an attempt finishes.

If sync stops, check the last attempt time and the guidance on **Sync status**.
Use **Activity** for affected items or **Check account** to inspect the connection.
**Retry sync** requests one normal sync after you fix the problem.
If a transfer may have taken effect, keep the files in place. **Recover and sync**
runs the usual recovery checks before continuing sync. For an interrupted
two-way restore, use **Resume download** before uploading changes.
Review conflicts before confirming a version.

Choose **Open account 2** to add another Google account in a separate
window. Sign in with the intended Google identity and choose a separate
empty folder. Each numbered window has independent settings, activity,
pause, resume, sync and disconnect controls. Check the tray menu title
before acting. To launch the second window directly, run
`grove-desktop --account 2`. Add `--tray-only` for its tray at login.
The second account uses `desktop2` in place of `desktop` in the paths and
service name below. The accounts share a destination registry.

From **Account**, check the connected email and
destination before choosing **Disconnect** or **Switch account**. If Google
cannot return an email, verify the local folder carefully. Resolve conflicts
and finish pending downloads or recovery first. Wait for any active sync
attempt to finish, or pause sync and retry after the attempt finishes.

Confirmation stops the managed service, disables login startup and removes
the desktop token and daemon configuration. Local and Drive files, the
OAuth client JSON, prior profile history and destination registrations stay
in place. This clears local credentials without revoking the Google grant.
If cleanup is interrupted, use **Finish disconnecting** before signing in.

Switching opens fresh setup. Choose a direction and client, grant Google
consent and select a new empty destination outside previously registered
folders. Canceling sign-in after disconnect leaves sync stopped.

Setup stores its configuration and OAuth record under
`$XDG_CONFIG_HOME/grove/desktop` (default `~/.config/grove/desktop`). The
first sync profile is under `$XDG_STATE_HOME/grove/profiles/desktop` (default
`~/.local/state/grove/profiles/desktop`). Each subsequent connection uses a separate token and profile with a unique suffix. Setup starts
`groved@desktop.service` with that profile and the selected destination
registry. This pre-alpha layout does not migrate older desktop profiles. Review the start-at-login checkbox before
starting sync. Closing the window leaves the service running. Reopen Grove
to check status or retry an incomplete setup. The status view works on
desktops without a tray.

While desktop sync runs, Grove sends Linux notifications for failures,
Google authorization problems and unresolved conflicts, even after you
quit the desktop app. Repeated alerts are grouped during a daemon session.
A new conflict or a problem recurring after a successful check can alert
again. Notifications omit paths, credentials and error details.

On desktops with notification actions, **Open Grove** opens sync status.
This needs a Freedesktop notification service and a systemd user manager
with access to the graphical session. If the action is unavailable, launch
`grove-desktop` normally. Sync continues without notifications.

With Waybar's tray module enabled, Grove shows an icon after creating its
desktop profile. Closing the window hides it while the icon is available.
Use **Open Grove** to reopen the window or **Quit Grove** to exit the desktop
app while sync continues. Without a tray host, closing the window exits Grove.

To launch just the icon at Sway startup, add this line to your Sway config
using the installed binary's absolute path.

```text
exec /absolute/path/to/grove-desktop --tray-only
```

Tray startup and **Start sync at login** are independent. If you only want
background sync, use the systemd user unit and check it with `grove status`
or `systemctl --user status`. For a CLI-managed profile, use the standalone
tray described below.

Inspect or stop background sync with standard user-service commands.

```sh
systemctl --user status groved@desktop.service
systemctl --user stop groved@desktop.service
```

## Linux desktop tray

After building, launch an indicator for your existing profile:

```sh
./bin/grove-tray --profile-dir /absolute/path/to/profile --name Personal
```

Enable the `tray` module in your Waybar right-hand modules if it is not already
present. The indicator shows daemon ownership, last recorded sync, and available
conflict/recovery information. It stays visible when the daemon is stopped;
Quit tray closes only the indicator. Status inspection needs no credentials or
network connection. A completed attempt is historical, not proof the remote
is currently synchronized.

Optionally append `--systemd-instance personal` for start/stop controls targeting
`groved@personal.service`. Controls require the unit's effective direct command
and private config to match the selected profile. Starting the indicator never
starts a service automatically. See the [desktop guide](contrib/desktop/README.md)
for installation, service linkage, icons, and opt-in session autostart.
Waybar 0.15.0 is verified; another independent tray host remains untested.

## Save desktop diagnostics

Choose **Save diagnostics locally** on the status page. Grove shows the
path to a new owner-only JSON report in that account’s configuration
directory. Review the report before sharing. Send only the report, never
the surrounding directory. Remove the report when you finish. Source
builds without a numeric package version display `development`.
