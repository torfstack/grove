# Google Drive sign-in without a client file picker

[GROV-20](https://torfstack.atlassian.net/browse/GROV-20) allows a user of
a configured Linux package to choose a direction and authorize Grove in
the system browser without setting up a Google Cloud project.

A distributor may explicitly supply a public Google Desktop app client.
A developer can override the default with an absolute file path at launch.
Unconfigured builds keep the picker. Configured builds offer it under
Advanced sign-in options. Do not silently substitute another identity when
a configured file is invalid. The webview only needs to know whether a
default is configured. Keep client fields and token data in Go.

Use the existing OAuth flow, scope checks, PKCE, loopback listener,
account selection prompt and token lock. A canceled or rejected sign-in
must leave the previous grant intact. Direction changes and refresh must
continue to use the client bound to the saved token. File selection,
disconnect, profile ownership and the CLI contract remain unchanged.

Verify default discovery, manual selection, invalid configuration,
cancellation and retry. Check both directions with the dedicated account.
Use only synthetic client data in package tests. Document production
ownership and verification blockers before public distribution.
