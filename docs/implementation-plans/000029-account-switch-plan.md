# Desktop account switching

Implement [specification 29](../spec/000029-account-switch-design.md).

1. Look up the connected Drive email on demand and show the local destination.
2. Verify confirmation, profile readiness and service ownership under the existing locks.
3. Stop sync, disable login, persist cleanup intent and remove only the bound desktop credentials and config.
4. Isolate future connections and reset the tray and setup view.
5. Exercise cancellation, failure, stale identity, retained data and restart with fake providers and run Linux checks.
