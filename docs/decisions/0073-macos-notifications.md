# Mac Companion sync notifications

[GROV-160](https://torfstack.atlassian.net/browse/GROV-160) applies the
[daemon notification policy](0027-linux-notifications.md) to the Mac
Companion. Use the existing problem tracker for failures, authorization
and conflicts. Keep a single pending snapshot per daemon. Only successful
delivery advances the saved generation. An unavailable helper or denied
permission leaves the next snapshot eligible for retry.

Bundle **Grove Alerts** as a separate background app inside the Companion
so Notification Center can relaunch it for a click after both windows quit.
The daemon maps the two exact desktop configuration paths to account
numbers. Only fixed identifiers and operations cross the process boundary.
The helper constructs all visible text. Each account owns a failure slot
and a conflict slot. The first healthy snapshot clears stale alerts from
a previous daemon session. Clearing never requests permission.

For development builds, ad hoc sign the nested Alerts bundle after
installing its plist. The executable alone did not establish the bundle
identity needed for the permission prompt on macOS 15.7.7. Keep the
account number first because Notification Center truncates long titles.
Distribution signing remains separate.

Install the native delegate before the application finishes launching.
Accept a default click only for a recognized identifier. Ask LaunchServices
to start the enclosing Companion with the corresponding account number.
The [single-instance window](0070-macos-companion-menu.md) then opens or
focuses that account. An in-flight click and a delivery request must both
finish before the helper exits. Bound the delivery process lifetime to
one minute and keep it outside the sync attempt.
