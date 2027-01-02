# Grove desktop

## macOS Companion on Apple Silicon

This is a development build. To explore the interface without connecting
Google Drive, use the [simulated preview](DEVELOPMENT.md#macos-companion-preview).
For a local check with disposable profiles, follow the
[Mac acceptance guide](TESTBED.md#apple-silicon-companion-acceptance).

### Connect an account

Build from the checkout with Command Line Tools, cgo and the pinned mise
tools. The following app connects to **real Google Drive**.

```sh
mise run build-macos-companion
open bin/companion/Grove.app
```

1. Keep the bundle in place. The background service records the path to
   the helper inside it. Select a [Google Desktop app client file](#if-grove-asks-for-a-client-file)
   if prompted. Grove stores the grant in your Mac Keychain.
2. Choose **Download only** or **Two-way** before signing in. The Mac build
   sets the direction during setup. Review the selected Drive folders and
   choose a new, empty, writable local folder. Choose **Start sync**.
3. When Grove shows a launch command, run that exact command in Terminal.
   Return to the same window and choose **Retry setup**. Let the initial
   download finish before editing files.
4. For a second account, choose **Open account 2** in the menu bar and
   repeat setup with a separate folder. Check the number on each window
   before changing settings or running its launch command.

### Everyday controls

**Cmd-W** hides the window. Use the numbered menu bar item to reopen it,
pause, resume or sync now. **Cmd-Q** exits that account’s interface and
leaves background sync running. **Stop background sync** unloads the helper
for this session. Finish an interrupted stop before restarting it.

In **Settings → Schedule and startup**, enable **Start at login** for each
helper you want to restart automatically. This leaves the window closed.
macOS may show a background item notice for `groved`. Turning startup
off leaves the current session running.
With startup off, follow the launch command again after logging in. Two-way
accounts can also watch local edits. Scheduled scans still catch missed
changes. **Grove Alerts** can notify you of failures and conflicts. Choose
**Options → Allow** when macOS asks about Grove Alerts. Each alert starts
with its account number. Click it to open that account. Disabling
notifications leaves sync running.

### If a sync stops progressing

- After going offline or waking the Mac, reconnect and choose **Sync now**
  or wait for the next scheduled scan. Keep the same profile and destination
  when resuming an interrupted transfer.
- If Google rejects access, use **Settings → Account → Sign in again** with
  the same account. For a folder permission error, restore access to that
  folder before retrying.
- If two Drive names look identical to the Mac filesystem, give one a
  distinct name on Drive. For example, change `Report` and `report` to
  `Report` and `Report archive`. Changing only the spelling of an accented
  character may still collide. Retry after correcting the names.
- If Grove reports another owner, stop the other sync process and wait
  for it to exit. Leave lock files and recovery data intact.

Review the [disconnect and reset behavior](DEVELOPMENT.md#macos-companion-sync)
before removing an account. Both preserve local and Drive files.

## Linux desktop setup and status

On Debian 13, Ubuntu 24.04, Fedora 45 and Arch Linux, optional [Nautilus and Dolphin add-ons](../contrib/filemanagers/README.md) show sync emblems and account actions on local files.

To install outside the checkout, [build a native package](../contrib/linux/README.md) on Debian, Ubuntu, Fedora or Arch.

For development, build the app on Linux with GTK4, WebKitGTK 6.0, pkg-config, and a C
compiler. Run it from a graphical session with a systemd user manager.

```sh
mise run build-desktop
./bin/grove-desktop
```

On native Linux, `mise run build-desktop` and `mise run build` restart active desktop services using this checkout’s `bin/groved`. Run the build in the same user session and XDG environment as the app. It waits up to five minutes for sync and settings changes to finish. If it times out, run the build again when idle. Paused accounts remain paused, and stopped services stay stopped. Reopen the desktop app to load UI changes.

Direct `go build` commands bypass automatic restart. If a previous build already replaced an active service’s executable, check that the unit belongs to this checkout and restart it once when idle with `systemctl --user restart groved@desktop.service` for Account 1 or `groved@desktop2.service` for Account 2.

Keep `grove-desktop` and `groved` in the same directory. To set up sync,
choose download-only (default) or two-way sync. On a configured build,
choose **Sign in with Google** and approve access in your browser.
Return to Grove to select a Drive root, folder scope and empty local destination.

For [credential storage](CLI.md#credential-storage), unlock your desktop keyring before signing in.

### If Grove asks for a client file

**Choose client and sign in** means this build needs a Google Desktop app
OAuth client JSON. If you have a configured package, check that you opened
the installed app instead of an older source build.

For a personal development build, enable the Drive API in your Google Cloud
project, configure the consent screen and add your dedicated test account
to the testing audience. Follow [Google’s Desktop app instructions](https://developers.google.com/workspace/guides/create-credentials#desktop-app)
to create a client and download its JSON. Save it outside your checkout and
sync folder. Select that file in Grove and keep it there for token refresh.
Never select a service account key or a saved token.

Google grants access across Drive. Your folder choices control what Grove
syncs. Start with **Download only** and a small folder, then check **Recent changes**
after the download. If access expires, unlock your keyring and retry. In
**Settings → Account**, use **Sign in again** with the same account to renew access.

### Developer options

Developers can use **Advanced sign-in options** on configured builds
or set an absolute path before launching a new desktop process.

```sh
GROVE_GOOGLE_CLIENT_FILE="$HOME/google_client_secret.json" ./bin/grove-desktop
```

See [package configuration](../contrib/linux/README.md#configure-google-sign-in)
for client ownership and release prerequisites.

### Sync settings and status

Two-way requires read-write access and supports either scope. Keep
Grove open for the initial download. Retry setup after interruption. Only
after population completes can the daemon upload local changes. Reconnect before setup to change direction.

The Companion opens on the current sync status. The landscape moves while
Grove reports an active sync. Read the status text for the result. The
desktop’s reduced-motion preference keeps the landscape, page transitions
and save feedback static.

Choose **Open folder**
to visit the local destination in your file manager. If the connection or
folder has changed, verify the destination under **Settings → Account**.
If a sync is using your credentials, the spinner stays visible while Grove
retries for up to two seconds. If the account is still busy, try again
after the sync finishes.

In download-only mode, open **Review skipped files** on Home to see which
files Grove couldn’t download and why. Examples include Drive shortcuts,
Google Forms and files missing a checksum. The other files can still sync.
An existing local copy of a skipped file may be out of date. Grove checks
again on the next sync. Before enabling two-way sync, resolve the issue or
exclude the affected paths and run **Sync now** to clear the warning.

### Browse Shared with me

Choose **Shared with me → Browse** on Home. Search the current list by
name or owner. Select a folder to see its contents and use the path above
the search box to go back. Choose **••• → Open in Drive** to open an
item online. Browsing fetches metadata only.

Choose **••• → Keep offline** for a supported shared file or folder.
Review the destination, download size and skipped items, then confirm.
Grove uses a folder named `Shared with me` beside your My Drive sync
folder. It must be empty or absent on first use. Each account needs its
own parent directory for direct downloads. Two items with the same local
name cannot share a destination. Folder downloads include future additions.
Ignore rules apply to direct selections using paths such as
`Shared with me/Scores/draft.pdf`. Use **Open folder** for the local directory
and **Stop syncing** to keep your copies without further transfers.

An existing My Drive shortcut keeps its current location and controls.
The browser also lists Google documents and restricted items that you can
open in Drive. Organization Shared drives are outside this collection.

### Open a shared folder or keep it offline

Add a shortcut in a synced My Drive folder to a folder another My Drive
account shared with you. Choose **Sync now** in Grove. Under **Shared
folders** on Home, choose **Open in Drive** to browse online. The local
folder starts empty. **Keep offline** downloads supported files there.
The optional Nautilus and Dolphin add-ons offer these actions when you
right-click the primary folder. Other shortcuts to the same target link
to that copy. Leave the hidden `.grove-shared-folder` marker in place.

### Share your edits

After the first download, choose **Review two-way sync → Allow uploads**
on Home. Move any private additions or edits outside the folder before
enabling uploads. Google may prompt for Drive write access. Sign in with
the same account. My Drive can stay download-only.

New folders, new files and edits through any linked path go to the shared
originals on the next sync if permissions allow. Local deletions stay
local. A rename can create a second file. Grove leaves the old one in
Drive. **Stop uploads** returns to download-only. **Stop syncing** keeps
local copies. Changing folder selection or ignore rules turns off shared
uploads. Check each folder again before re-enabling them.

Grove preserves conflicting changes. If someone edits during upload,
check the file’s versions in Drive, stop uploads, then select **Reviewed ·
Resume downloads**. Grove verifies the saved versions before clearing its
private conflict copies. If the original shortcut moves or access changes,
restore its location and permissions to resume.

Nested shortcuts and Google-native documents stay online. Grove skips
files over 500 MB and limits each folder to 5 GB of tracked content.
See [shared folder safeguards](decisions/0067-shared-access.md).

### Activity

**Recent changes** shows up to three recent file operations. Expand an
entry for its path and exact time. Choose **View all** to filter Activity
by direction and outcome. A completed transfer tells you about that file.
Check the status above for problems with the rest of the sync.

During longer file transfers, Home shows separate download and upload bars.
Each shows bytes transferred, the recent speed and how many files finished.
When the total size is unknown, the bar has no percentage. A bar can stay at
99% while Grove verifies the last file. The banner shows when the whole sync
finishes. Brief transfers can finish between updates.

Expand **Sync details** for exact attempt and scheduled check times when
available. During a planned transfer, pending counts include the current
file. A file added after scanning may appear on the next check. When a
problem needs attention, use the action below the status summary.

**Recent changes** and **Activity** hide skipped checks for unchanged files
and metadata-only changes by default. Choose **Settings → Activity and
exclusions → Show routine file checks** to include them for this account,
including in the activity counts and the **Skipped** filter.

Grove highlights conflicts in both lists. **Skipped · Conflict** means Grove
skipped that operation to protect conflicting versions. Check the main status
to see which conflicts still need review.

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

Under **Settings → Theme**, choose **System** (the default) to follow
your desktop, or select **Light** or **Dark**. Grove remembers your choice
on this computer. You can change it even when the sync service is stopped.

Open **Settings** to see the current values. With the service running,
use **My Drive** to review folder or direction changes. Cancel a review
to keep the previous selection. **Schedule and startup** offers preset
intervals, custom seconds and start at login. Save each change separately.
For uploads, finish a download and grant write access. Returning to
download only keeps the Google grant.

If a saved folder is unavailable, choose the folders you still want,
review the changes and select **Replace selection**. Deselected folders
remain on disk. **Download pending** means Grove still needs to download
newly included content. If you see **Direction unavailable**, check the
service before relying on uploads.

In **Settings → Schedule and startup**, the **Start at login** and **Watch for local file changes** checkboxes save immediately. **Save interval** applies only to the scheduled interval.

For two-way sync, select **Watch for local file changes** for each account where you want faster uploads. Watching starts off. Enabling it starts a scan. After that, Grove normally starts a sync within a second or two of the last edit. Large batches, active transfers and failed attempts can delay that sync. Scheduled scans continue to check Drive and catch missed events.

Pausing suspends watching. Resuming starts a scan. Switching to download only turns watching off. If the service stops because Linux cannot watch the folder, choose **Turn off local file watching** on Status, then **Retry service setup**.

In **Settings → Bandwidth**, set separate upload and download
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

Choose **Settings → Account → Set up account 2** to add another Google
account in a separate window. Once configured, use **Open account 2**
to return to that window. Sign in with the intended Google identity and choose a separate
empty folder. Each numbered window has independent settings, activity,
pause, resume, sync and disconnect controls. Check the tray menu title
before acting. To launch the second window directly, run
`grove-desktop --account 2`. Add `--tray-only` for its tray at login.
The second account uses `desktop2` in place of `desktop` in the paths and
service name below. The accounts share a destination registry.

From **Settings → Account**, check the connected email and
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

### Reset Grove

To repeat first-run setup, choose **Settings → Account → Reset Grove…**.
Check the email and local folder in the confirmation window. Wait for any
sync to finish, resolve conflicts and complete recovery first. If you have
local edits you want in Drive, verify that they uploaded before resetting.

**Reset Grove** stops this connection’s background service and turns off
start at login. It removes the generated service unit, daemon configuration,
local Google credential, sync history, activity and folder reservation for
this connection. Grove returns to sign-in with **Download only** selected
and restores the app’s **System** theme. If interrupted, choose **Finish
reset** in the same account window.

Your local and Drive files stay in place. Unsynced edits remain local.
The OAuth client file, Google grant, other connections and previously
disconnected profiles stay intact. Grove keeps lock files, a small marker
that prevents the old profile from running again, and the shared registry.
To keep history and the folder reservation, use **Disconnect** instead.

Choose an empty folder for the new setup. To reuse the same path, **wait
until reset finishes**. Move the old folder somewhere safe outside synced
folders, then create an empty folder at the old path. Keep the old copy
until you have checked the new download and any local edits.

### Setup files and recovery

Setup stores its configuration and OAuth record under
`$XDG_CONFIG_HOME/grove/desktop` (default `~/.config/grove/desktop`). The
first sync profile is under `$XDG_STATE_HOME/grove/profiles/desktop` (default
`~/.local/state/grove/profiles/desktop`). Each subsequent connection uses a separate token and profile with a unique suffix. Setup starts
`groved@desktop.service` with that profile and the selected destination
registry. This pre-alpha layout does not migrate older desktop profiles. Review the start-at-login checkbox before
starting sync. Closing the window leaves the service running. Reopen Grove
to check status or retry an incomplete setup. The status view works on
desktops without a tray.

If Status shows **Service stopped** or **Service unavailable**, choose
**Retry service setup**. Grove checks the existing service and profile
before starting sync. Your pause and start-at-login preferences stay in
place. Sync controls return when Grove confirms the service owns the profile.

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
starts a service automatically. See the [desktop guide](../contrib/desktop/README.md)
for installation, service linkage, icons, and opt-in session autostart.
Waybar 0.15.0 is verified; another independent tray host remains untested.

## Save desktop diagnostics

Choose **Settings → Help and diagnostics → Save diagnostics locally**.
If Settings is unavailable, expand **Sync details** to find the same action. Grove shows the
path to a new owner-only JSON report in that account’s configuration
directory. Review the report before sharing. Send only the report, never
the surrounding directory. Remove the report when you finish. Source
builds without a numeric package version display `development`.
