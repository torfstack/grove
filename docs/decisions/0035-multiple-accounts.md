# Bind each desktop process to one account

For [GROV-22](../spec/000035-multiple-accounts-design.md), use two numbered
desktop instances. A fixed process binding keeps delayed callbacks, pending
confirmations and tray actions attached to their original account. Each
instance uses the [disconnect procedure](0030-account-switch.md).
The default instance is desktop and the second is desktop2. Pin their
shared registry in the Grove configuration directory so a change of state
home cannot bypass existing reservations. Allow brief contention on registry
updates while keeping profile and destination acquisition exclusive.
