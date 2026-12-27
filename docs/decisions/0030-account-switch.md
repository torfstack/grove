# Disconnect before switching accounts

Accepted for [GROV-13](../spec/000029-account-switch-design.md).

Keep the desktop unit and destination registry. Retain prior profile state
and allocate fresh credential and profile names after each disconnect.
This keeps old bindings away from future grants and preserves destination
overlap checks. Old destinations remain reserved, even when empty.

Require an idle profile and verify the stopped, disabled service before
committing cleanup intent. Remove local credentials under the token lock.
Keep the OAuth client file and leave remote grant management to Google.
A pending disconnect can finish cleanup after a crash. It cannot restart
the old service or accept another grant. New consent is a separate step,
so failure leaves the desktop disconnected.
