# Configure the desktop OAuth client at packaging time

[GROV-20](../spec/000033-desktop-google-sign-in-design.md) implements
the distributor-supplied option in [decision 17](0017-linux-desktop-setup.md).
The publisher owns the Google Cloud project, branding, scope justification,
support contacts, quota and ongoing verification. The project still needs
an approved production client before a public Grove release.

Google treats [installed applications](https://developers.google.com/identity/protocols/oauth2/native-app)
as public clients. Anyone with a package can extract both desktop client
fields. Package only an identity explicitly approved for that purpose.
Never package a server credential, test grant, user token or web client.
The packaging tool reconstructs the minimal installed-client document in
the staging tree. It ignores supplied endpoint URLs and unrelated fields.
OAuth endpoints remain fixed by Grove. Release tooling must keep the source
file outside version control and avoid printing its contents.

Use a stable file at `/usr/share/grove/google-client.json`. This lets the
desktop and background service use the existing token record and client
ID checks. The developer override and file picker apply to interactive
sign-in only. Do not change the client ID or omit the client file during
upgrades. A missing file or mismatched ID blocks use of the stored grant.
A fresh authorization with a different identity requires explicit user
action. No refresh token is bundled or migrated.

## Release prerequisites

1. Follow [Google's OAuth policies](https://developers.google.com/identity/protocols/oauth2/policies).
   Use separate Google Cloud projects for testing and production. Enable
   the Drive API and create a Desktop app client. Set the consent branding,
   audience, support and developer contacts. Add the dedicated account as a
   test user for external testing. Provide a verified domain, public homepage,
   terms and privacy policy for production.
2. Configure and justify the [Drive scopes](https://developers.google.com/workspace/drive/api/guides/api-specific-auth).
   Download only requests `https://www.googleapis.com/auth/drive.readonly`.
   Two-way requests `https://www.googleapis.com/auth/drive`. Both are
   restricted. The sync engine needs to discover existing files throughout
   the selected tree. Per-file access would change that behavior.
3. Complete restricted-scope verification for public use. Confirm any
   assessment obligations with Google, especially if restricted data is
   ever sent through publisher servers. Grove currently talks directly
   to Google from the user's machine. Review
   [sign-in branding](https://developers.google.com/identity/branding-guidelines)
   before submission. Record the publisher's approval and client ownership
   outside Git. A successful test grant does not establish approval.
