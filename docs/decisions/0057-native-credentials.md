# Native OAuth credentials

[GROV-132](https://torfstack.atlassian.net/browse/GROV-132) selects OS storage for new desktop sign-ins and default CLI authentication. Explicit CLI paths support headless setups. No pre-release migration or scanning for old grants. The Google desktop client JSON remains a separate input.

## Identity and publication

Keep the canonical token path as the profile binding and lock identity. Under that lease publish a private JSON reference containing a random nonce before creating a credential. Derive the lookup key from the canonical path and nonce. This keeps local paths, account names and Google identifiers out of searchable attributes and prevents a copied reference from targeting the original connection. Moving the reference changes its identity.

Store the whole validated auth record as one secret. A failed initial write can leave a reference without an item. Retry sign-in at the same path. Replace an existing item in place, never delete it first. A provider timeout can leave the outcome unknown. Fail the operation, retain the reference and reopen before retrying. Never write a file as recovery. Refresh pins the reference, verifies persistence before using changed tokens and retains an omitted refresh token. Verify staged grants in memory. During disconnect keep the existing retry marker and lease until item deletion succeeds or absence is confirmed.

## Platform choices

Use Grove’s existing godbus dependency for [Secret Service](https://specifications.freedesktop.org/secret-service/latest/). Use the local user bus with the plain session algorithm. This trusts the session bus and provider with the secret. It does not isolate malicious code running as the same user. Search across collections, reject ambiguous matches and never request an unlock prompt from background operations. Bound D-Bus calls to five seconds for routine access and one minute for initial sign-in. GNOME Keyring and KWallet can differ in collection unlock behavior.

Use [Keychain Services](https://developer.apple.com/documentation/security/keychain-services) generic passwords on Darwin with cgo. Disable interactive access during lookup and updates. OS access controls may require the user to allow the installed executable. Portable builds without the native API report an error. File mode retains owner-only permissions, regular-file checks, temporary-file sync and rename.
