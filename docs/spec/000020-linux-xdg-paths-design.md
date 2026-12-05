# Linux XDG configuration and state paths

Status: approved. [Issue #38](https://github.com/torfstack/grove/issues/38).

## Layout

Use one Linux path resolver for Grove defaults. Use absolute environment
values and the XDG defaults for unset, empty, or relative values. Keep
explicit CLI paths as supported inputs and keep macOS defaults as they are.

- `$XDG_CONFIG_HOME/grove` (default `~/.config/grove`) holds settings,
  daemon JSON, private OAuth records, and desktop setup metadata.
- `$XDG_STATE_HOME/grove` (default `~/.local/state/grove`) holds the shared
  destination registry and new desktop sync profiles. Keep journals, status,
  and profile locks together inside each profile. The user still chooses
  where synced files are stored.

## Pre-alpha cutover and interrupted setup

Use the new layout without migration or fallback for legacy desktop profiles.
If older desktop state or a conflicting unit is present, stop setup and
report that it requires explicit operator action. Leave the old profile,
service, credentials, and synced files in place.

Record the absolute profile path in each new setup record before preparing
the profile. Resume interrupted setup with that saved path. A changed
environment or incomplete setup must never silently select a second profile
or bypass a pending journal. The CLI's explicit profile binding remains
supported.

## systemd user services

Use systemd's `%E` config root in the generic `groved@.service` template.
Keep the desktop-generated unit bound to a verified absolute config path.
Honor the user manager's actual unit search directories, and document that
its XDG environment and the session's must agree for generic units. Check
the effective command/config before starting a service and surface a
mismatch in the desktop app. Ensure a desktop-generated service uses the
same destination registry as the setup process. Refuse to overwrite a
conflicting loaded unit. Keep profile and registry selection independent of
the window and tray.

## Verification

- Exercise unset, empty, absolute custom, and relative XDG values.
- Create a desktop profile with distinct config and state roots, reopen it
  with the saved binding, and recover interrupted setup without a second
  profile. Verify that legacy desktop state and conflicting units block setup
  without changing existing files.
- Use a disposable systemd user fixture to verify config and registry
  resolution for customized paths. Verify manager/session mismatches are
  reported before service control.
- Run the pinned format, lint, offline and race checks and Linux desktop
  build. This slice needs no live Drive access.

Packaging remains tracked separately. This slice introduces no cache or
runtime-directory requirements.
