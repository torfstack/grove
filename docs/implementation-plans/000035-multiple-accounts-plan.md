# Concurrent accounts

Implement [spec 35](../spec/000035-multiple-accounts-design.md).

1. Assign account-specific paths, pin one destination registry and verify
   service ownership before any action.
2. Route window launches, tray actions and notification activation by account.
3. Exercise failed authorization, overlap rejection, concurrent sync,
   interrupted setup, restart and disconnect with isolated fixtures.
