# Linux private beta release gates

[GROV-43](../spec/000049-release-readiness-design.md) retains
[unsigned release drafts](0036-linux-release.md). Public distribution
is pending the following decisions. The project remains pre-release.

## Implemented checks

Use a numeric major.minor.patch with no leading zeroes, such as 0.1.0.
Reserve 0.0.0 for the local upgrade baseline. Release tags add a single
`v` prefix. Build all four targets at one reviewed commit, verify the
installed version and architecture against the intended target and test
upgrades. A new release should increase the version. Do not reuse a
published tag. A dry run uses 0.0.2 and creates no release.

The packaging script passes the numeric version to the desktop diagnostic
report. Source builds fall back to development. The Linux package includes
the Go license and the license files found by `contrib/linux/notices.sh`.
Rebuild the inventory at each release since build tags affect the result.

| Linux Go dependency | Pinned version | License in module |
| --- | --- | --- |
| cloud.google.com/go/compute/metadata | v0.10.0 | Apache-2.0 |
| github.com/godbus/dbus/v5 | v5.2.4 | BSD-2-Clause |
| github.com/spf13/cobra | v1.10.2 | Apache-2.0 |
| github.com/spf13/pflag | v1.0.10 | BSD-3-Clause |
| github.com/wailsapp/wails/v3 | v3.1.0 | MIT |
| golang.org/x/oauth2 | v0.38.0 | BSD-3-Clause |
| golang.org/x/sys | v0.51.0 | BSD-3-Clause |
| golang.org/x/term | v0.46.0 | BSD-3-Clause |

## Owner decisions before distribution

- **License.** The checkout lacks a top-level Grove license. RPM and Arch
  use LicenseRef-Grove. The rights holder must select terms, add the text,
  update package metadata and review bundled assets and transitive notices.
  Review GTK and WebKitGTK separately as system dependencies.
- **Signing.** Choose a publisher, key custody, rotation, revocation and
  independent fingerprint distribution. The proposed detached signature
  covers the manifest for a single version. Build jobs receive no signing
  key. Native package and repository signatures need separate decisions.
- **Google.** Assign the publisher project, support contact and verified
  branding. Follow [decision 33](0033-desktop-google-sign-in.md) for a
  stable installed client and consent. Document why both Drive scopes are
  needed and complete the applicable [Google verification steps](https://developers.google.com/workspace/drive/api/guides/api-specific-auth).
  Test upgrade and refresh with the approved identity. Keep user credentials
  and test grants out of release artifacts. Drafts still use the file picker.

## Local verification rehearsal

[GROV-144](https://torfstack.atlassian.net/browse/GROV-144) adds a
[local signing and verification rehearsal](../../contrib/linux/README.md#rehearse-signed-updates).
Run `mise run test-release-signing` with GnuPG and GNU coreutils.
It uses a fresh keyring and synthetic packages. It checks all four targets,
single-package verification and rejection of an unexpected version, missing
target, altered file and regenerated manifest with the old signature.

For a future signed release, create SHA256SUMS from the final package files
in a clean staging directory. Have the designated signer review and sign
that exact manifest. Distribute it with its detached signature. In a clean
directory containing those packages, use a dedicated public keyring whose
fingerprint has been independently confirmed. Verify the signature before
using the manifest, then check that the intended package appears and passes.
See the [gpgv manual](https://www.gnupg.org/documentation/manuals/gnupg/gpgv.html).

```sh
gpgv --keyring "$GROVE_PUBLISHER_KEYRING" SHA256SUMS.sig SHA256SUMS &&
    sha256sum --strict -c SHA256SUMS
```

The current workflow emits individual unsigned checksums. No production
key, signed manifest, production OAuth approval or distribution license
was created by this rehearsal.
