# Restore Google access to a configured desktop account

[GROV-39](https://torfstack.atlassian.net/browse/GROV-39) adds a user-initiated
browser grant from Account. Pin the resolved My Drive identity during setup,
even if the sync root is nested. Require a matching account, OAuth client and
the access needed by the current mode. Preserve the existing grant until
validation succeeds. Do not disconnect, change profile data or resume paused sync.
