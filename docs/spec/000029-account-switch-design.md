# Desktop account switching

[GROV-13](https://torfstack.atlassian.net/browse/GROV-13) covers one configured Linux desktop profile at a time.

Open Google account from sync status to see the Drive email and destination.
Request identity on demand to keep normal status offline. If email lookup
fails, explicitly show that the identity is unavailable. Allow local
disconnect by destination so an expired grant cannot trap the user.
Explain what stays and what is removed before confirmation. Cancel leaves
the service and profile connected.

Require idle sync, a matching profile and desktop unit, completed population
and no unresolved conflicts or recovery. Stop the service and disable login.
Keep local files, Drive data, client JSON, sync history and registrations.
Remove the desktop token and daemon config. Support retry after interruption.

Switching disconnects first. Reset the tray, folder selections and setup
choices. Require fresh Google consent and explicit setup with a separate
empty destination and independent token and profile. Failed or canceled
new authorization cannot reconnect the old profile or start uploads.
