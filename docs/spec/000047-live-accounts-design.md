# Two-account live acceptance

[GROV-41](https://torfstack.atlassian.net/browse/GROV-41) extends [account isolation](000035-multiple-accounts-design.md). Run only with explicit live enablement and two distinct disposable test accounts. Keep credentials and provider IDs outside logs and Git. Stop if either grant, service or destination cannot be identified unambiguously.

1. In a disposable Linux login, set up disjoint local directories and fixture-owned remote folders. Give each a different small canary and verify both services complete simultaneous downloads. Check contents and absence of the other canary.
2. Pause one service. Change both remote canaries. Confirm only the running service advances, restart it, then resume the paused service and verify convergence.
3. Disconnect the second account. Verify its service stops, retained local files are intact and a fresh change still reaches the first account.
4. Stop the remaining service and remove only recorded fixtures after confirming ownership. Verify cleanup independently in both accounts. Record outcomes and any unresolved cleanup without identifiers.
