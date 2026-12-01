# Linux desktop setup and status

Status: approved, 2026-12-01.

## First milestone

A Linux user can open Grove, sign in with Google, browse owned My Drive
folders, choose a local destination, start a selective sync, and return later
to see its status. The systemd user service owns background sync after setup.
Closing the window leaves sync running. The setup review includes a visible
start-at-login option, enabled by default, applied when the user confirms.

Use a Wails window with a Go backend. The existing tray serves users of
compatible desktops and the window works without a tray host. Extending the
tray alone would leave first-run setup on the CLI. Hosting sync inside the
window would tie sync lifetime to the UI. The selected design reuses the
existing engine, offline status, and service lifecycle.

## Setup and status

1. Start the existing OAuth flow in the system browser. Store credentials with
   Grove's existing private token storage and use the existing token-session
   locking. Show cancellation, retry, and configuration errors in the window.
   Resolve OAuth client provisioning during implementation planning.
2. Open at My Drive and browse folders hierarchically. Allow My Drive itself
   or an eligible folder as the profile's bound root. Under that root offer
   the whole root or selected subtrees. Keep IDs in backend state and show
   paths to the user. Apply the shared normalization rules and require a
   nonempty subtree selection to start setup. Failed or incomplete listings
   preserve the user's choices and offer retry.
3. Pick a local destination and review the root, folder scope, destination,
   and login setting. Use the existing initial sync destination validation.
   Create a download profile with the confirmed selection using the same
   initialization path and concurrency controls as the CLI. Persist selection
   before any sync writes. A retry resumes compatible setup and rejects
   mismatched bindings. Setup never takes ownership of an existing profile
   or service silently.
4. Configure and start the matching user service using the established
   systemd template. The window reports setup progress, checks actual daemon
   and profile status, and identifies the failing step when startup fails.
   Enable login start if requested. If an intermediate step fails, preserve
   the profile and completed work and let the user retry from the failed step.
5. On reopening, show the configured profile, service state, last attempt,
   and actionable errors or recovery guidance from existing offline status.
   Conflict resolution, edits to selections on existing profiles, and
   multiple-profile management are later desktop work.

## Backend boundaries

Expose narrow setup and status operations to the frontend. Reuse shared Go
auth, Drive discovery, profile initialization, and status code. Keep token
contents out of frontend state and keep credentials and Drive IDs out of logs.
Run profile mutations through existing locks and validate that the systemd
instance belongs to the profile before controlling it. Derive controls from
observed service and profile state. First-run interruption, partial listings,
and daemon contention follow the existing engine safety rules.

The implementation plan will settle the Wails version and Linux dependency
checks, OAuth client provisioning, and user unit installation and retry
mechanics against a current checkout of upstream main.

## Acceptance

- Exercise whole-root and selective setup with a fake provider. Verify nested
  normalization, excluded siblings, interrupted initialization, and
  idempotent retry after service startup failure.
- Run the real UI on Linux, using Sway for local acceptance. Verify setup and
  status without a tray watcher and exercise the user service with a
  disposable profile. Close the window, observe another sync cycle, reopen
  it, and verify status. Verify both visible login-setting choices and the
  actual service enablement state.
- With explicit live-test enablement, repeat sign-in, browse, selection, and
  content verification using the dedicated account, fixture-owned data, and
  disposable paths. Verify that only the chosen scope is downloaded.

## Dependencies

- [Selective folder sync on upstream main](https://github.com/torfstack/grove/blob/08bc98353a3fda314ed436b9844f291812c817bd/docs/spec/000016-selective-folder-sync-design.md)
- [Systemd user service](000010-systemd-user-service-design.md)
- [Linux tray companion](000014-linux-freedesktop-tray-design.md)
