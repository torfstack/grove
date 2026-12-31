# Reset a single desktop connection

[Issue #167](https://github.com/torfstack/grove/issues/167) adds a separate
confirmed action for returning to first-run setup. [Disconnect and Switch
account](0030-account-switch.md) continue to retain profile history and
reservations. Reset applies only to the connection shown in the review.
The appearance preference belongs to the app.

Reuse disconnect’s identity check, idle profile checks, service ownership
verification and credential removal. Persist the reset intent before
removing credentials. Bind retries to the same connection. While cleanup
is pending, refuse sign-in, normal setup retry and ordinary disconnect.

Remove only known private records. Replace the validated sync baseline
with a durable marker before releasing the exact profile and folder pair
under the registry lock. A missing baseline could let a stale caller
initialize a new profile. The marker blocks that and lets a retry recognize
completed retirement without touching a new owner’s reservation. Keep the
shared registry pin and lock files. Remove only the verified generated
unit and reload the user manager before rotating the connection generation.

Reset never changes files in the local destination or Drive. Reuse requires
an empty destination and fresh setup. Never enumerate old profiles for
deletion or infer ownership from a directory name.
