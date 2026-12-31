# Grove command line

Run `mise install` and `mise run build` from the repository root.
Use `grove` for individual operations and `groved` for [periodic sync](#periodic-sync-on-linux-and-macos).

## Sign in

Authenticate with a Google Desktop app client JSON:

```sh
./bin/grove auth --client-secret ~/google_client_secret.json
```

This opens the system browser and requests read-only Drive access. To allow
fixture creation and two-way sync, explicitly request write access:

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
are not the baseline. Grove rejects version-1 profiles without attempting recovery.
New profiles start at version 2. Explicit two-way sync records the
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
`~/.local/state/grove/destinations`). Registrations retain profile ownership.
The CLI has no reset command. [Reset Grove](DESKTOP.md#reset-grove) releases
only the reviewed desktop connection’s reservation. Keep the profile and
registry records together. Never delete them to bypass a conflict.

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
guide](../contrib/systemd/README.md) supports background operation of existing
profiles on Linux. General CLI configuration reload and macOS background installation remain future work.
