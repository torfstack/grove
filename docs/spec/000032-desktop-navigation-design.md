# Linux desktop navigation and sync dashboard

[GROV-19](https://torfstack.atlassian.net/browse/GROV-19) helps users
answer three questions when opening Grove. Is sync running? What happened
on the last attempt? Does anything need attention?

Use a persistent header for Status, Activity, Settings and Account. Show
only destinations available to the current setup. Keep the existing setup
sequence and focused conflict review and confirmation screens. Mark the
current page for assistive technology and focus the destination heading
on navigation. Refresh status without taking focus from a control.

Group controls and the state summary above transfer counts and profile
details. Show recovery and conflict actions near the summary. Keep
pending counts separate from results of a finished attempt. A last recorded
syncing phase alone cannot establish that the service is running. Use the
existing ownership checks. A failed check cannot establish a network outage.
Keep explanations tied to known causes and avoid inventing a success time.

Group settings by schedule and startup, bandwidth, direction and folders,
and exclusions. Preserve preview, confirmation and service checks. Keep
the existing daemon, tray, configuration schema and OAuth flow unchanged.

Check narrow and default windows, light and dark themes, keyboard focus,
long paths and stale status responses. Verify normal, paused, syncing,
failed, unavailable, recovery and conflict views with isolated data.
