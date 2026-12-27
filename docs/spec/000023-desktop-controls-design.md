# Linux desktop controls

[GROV-4](https://torfstack.atlassian.net/browse/GROV-4) allows one change at a time for a verified running desktop service. Read the interval and direction from its config, login from systemd, and selection from the profile. Keep the setup record for initial provisioning. Never change root, destination, profile or registry through these controls.

Require a reconciled whole root and write consent for uploads. Stage new credentials privately and verify ownership of the chosen Drive root before replacing the grant. Download mode retains the existing authorization. Allow selection changes only in download mode using the engine's existing retained-file and recovery rules.

[GROV-10](https://torfstack.atlassian.net/browse/GROV-10) persists pause across window exit and service restart. Finish in-flight work before reporting paused. Resume immediately schedules reconciliation.

[GROV-11](https://torfstack.atlassian.net/browse/GROV-11) queues one manual request per profile. Reject paused requests. Coalesce pending requests and clicks during an active manual attempt. Show queued, running and result states. Measure the next interval from completion.
