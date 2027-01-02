# Building and testing Grove

Start with [project status](STATUS.md), [product scope](PRODUCT.md),
[architecture](ARCHITECTURE.md), and [roadmap](ROADMAP.md).
The [Drive testbed](TESTBED.md) describes live testing.

## macOS Companion sync

Build on a Mac with Command Line Tools, cgo and the pinned Go toolchain.
Run the checks in a graphical session.

```sh
mise run test-macos-companion
mise run test-macos-agent
```

The first task builds the app, exercises the shared controls against simulated
Drive and checks window close, repeat launch, LaunchServices reopen and quit
with disposable homes and two numbered windows. A test build of Grove Alerts
simulates permission denial and clicks without using Notification Center.
The second task checks restart,
shutdown and account isolation with disposable paused launchd helpers. Neither check requires Google credentials.

**Opening the built app normally uses your real account.** Keep the app
at a stable path because launchd records the bundled helper location.
Run `open bin/companion/Grove.app` and follow the [client and folder
instructions](#macos-companion-setup). This app shares the setup build’s
saved sign-in. Choose the sync direction carefully. To open a second
window choose **Open account 2** in the menu bar or run
`bin/companion/Grove.app/Contents/MacOS/grove-desktop --account 2`.
Normal launch opens account 1. Repeat setup for each account with a separate
empty folder. Use the command from the matching window each time.

1. Review the folders and choose **Start sync**. Two-way setup downloads
   the selection before enabling uploads. Keep the window open through
   preparation.
2. When Grove shows a [verified launch command](decisions/0069-macos-desktop-agent.md),
   run it in Terminal. Wait for status to refresh, then choose **Retry setup**
   to finish. If a sync holds the profile lock, retry after that run finishes.
3. Use **Pause sync**, **Resume sync** and **Sync now** from Home or the
   menu bar. **Cmd-W** hides the window. Open Grove again from the menu
   bar or Finder to return to the same window. **Cmd-Q** exits the UI
   and leaves the helper running.
4. To launch the helper at future logins, enable **Start at login** under
   **Settings → Schedule and startup**. This defaults to off. Disabling it
   keeps the current job running. With startup off, follow the displayed
   manual loading instructions after your next login.
5. **Stop background sync** in the menu bar stops and unloads the current
   job. If interrupted after termination, choose **Finish stopping sync**.
   To restart in the same login session use the command shown in
   Grove. To prevent startup at the next login, turn off the setting too.

The first sync problem may prompt for notification permission for **Grove
Alerts**. Manage it under **System Settings → Notifications**. See the
[manual banner check](TESTBED.md#mac-companion-notification-acceptance).

For a two-way account, enable **Watch for local file changes** under
**Settings → Schedule and startup**. This defaults to off. Edit a file
in a selected folder and check for a scan before the scheduled interval.
Pausing releases the watch. Resume starts a new watch and scans the folder.
If watching fails, choose **Turn off local file watching** on Home and
restart the helper. The standalone Mac daemon still rejects `watch_local`.

Under **Settings → Account**, review the account and destination before
confirming disconnect or reset. Both stop that helper, disable its login
startup and clear its saved sign-in. Disconnect retains the old reservation.
Sign in again with a new empty folder. Reset also clears this connection’s
history and settings, releases its folder and restores the app’s System theme.
Neither operation deletes synced files. If interrupted, finish the pending
action in that window before setting up another connection there.

For a build without tests, run `mise run build-macos-companion`. For an
isolated demo use the [simulated preview](#macos-companion-preview).

## macOS Companion setup

With Command Line Tools, cgo and the pinned Go toolchain, run the following
in a graphical Mac session.

```sh
mise run test-macos-setup
open bin/setup/Grove.app
```

The test opens the welcome screen using a disposable home and exits before
sign-in. For a build alone, use `mise run build-macos-setup`.

**The setup app uses a real Google account.** Choose a Google Desktop app
client JSON and leave it at a stable path outside the repository and sync
folder. A developer can set `GROVE_GOOGLE_CLIENT_FILE` to an absolute path
when launching the executable directly. It takes precedence over an optional
publisher client in `Contents/Resources/google-client.json`. The build
does not copy credentials into the bundle.

Choose download only or two-way before authorizing in your browser. Grove
stores the grant in Keychain. Reopening the window with a saved grant can
read the Drive folder list. Choose a Drive root, optional subfolders and an
empty writable local folder. **Review setup** shows the proposed selection.
Closing the app discards folder choices and keeps the sign-in. This build
cannot start sync or install a login item. Use the separate preview below
for simulated data.

## macOS Companion preview

In a graphical Apple Silicon session with Command Line Tools, cgo and
the pinned Go toolchain, run these commands from the repository root.

```sh
mise run test-macos-preview
open bin/preview/Grove.app
```

The test builds the bundle, checks the simulated bindings and opens a
window that navigates Home → View all → Back → Settings → Back. It exits
after the last check. For a build alone, use `mise run build-macos-preview`.
You can also double-click `bin/preview/Grove.app` in Finder.

The window title identifies the simulated account. Status, account and
activity come from memory. Actions that require a service, including saving
sync settings and opening folders, are unavailable and may show errors.
The theme preference can persist locally. The preview has its own bundle
identifier and contains no daemon or CLI. The regular Mac build still
produces the menu-bar app at `bin/Grove.app`.

## Local checks

Development tools are pinned in [mise.toml](../mise.toml). Install them with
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

Edit the Companion components and TypeScript in `frontend/src`. Run
`mise run build-frontend` and commit the regenerated
`cmd/grove-desktop/assets/app.js` with the source changes. CI checks the
bundle against a fresh build. Run `mise run lint` for ESLint and strict
Svelte checks and `mise run test-ui` for browser coverage. These tasks
install locked dependencies with Bun. Node and npm are unnecessary.
The frontend build leaves running sync services alone. The full
`mise run build-desktop` task can restart a development daemon.

Formatting uses `mise run fmt` (gofmt). The pinned golangci-lint checks formatting,
unchecked errors, suspicious code, unused code, and ineffective assignments.
Its explicit rule set in `.golangci.yml` includes tests and protects engine import boundaries.
Lint also runs actionlint, ShellCheck and ESLint. The first run installs locked
frontend tools with the pinned Bun version. The metrics tasks check production limits and indirect engine imports. They also report file sizes, method counts and package dependencies.
Coverage reports statement totals by package and changes in CI. For Linux with native
Wails dependencies, see the [desktop checks and coverage commands](CODING.md#coverage-and-maintainability).

See the [test command table](TESTBED.md#test-commands) for opt-in desktop,
service, reliability, package and live Drive checks.

Run [`mise run test-login-reboot`](TESTBED.md#graphical-login-and-reboot)
on Linux x86-64 with Docker to verify startup in a disposable Debian VM.
Only the guest reboots. The test uses committed sources and synthetic Drive
data. It requires no Google account or host graphical session.

Run [`mise run bench`](TESTBED.md#offline-sync-benchmarks) to compare
initial, idle and one-file sync on flat and nested trees of 1,000 files.
Benchmarks are offline and excluded from routine CI.

Run [`mise run test-ci`](decisions/0039-workflow-tests.md) on Linux with
Python 3 and PyYAML to test workflow job selection locally. The suite runs
repository code directly on the host. Use a trusted checkout.

## Continuous integration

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
for ready pull requests targeting `main`. See [review policy](decisions/0021-codex-reviews.md).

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

## Refresh the README screenshots

Run `mise run screenshots` on Linux with Chromium. The desktop fixture first
runs the [browser checks](TESTBED.md#desktop-navigation), then renders
the production assets with synthetic sign-in and transfer data. Previews
use a fixed clock in UTC and a 460 × 560 iframe to avoid Chromium’s minimum
window width. Inspect `docs/signin.png` and `docs/status.png` before committing.
Fonts can vary by host.
