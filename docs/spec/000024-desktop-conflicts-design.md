# Review conflicts on Linux

[GROV-5](https://torfstack.atlassian.net/browse/GROV-5) extends the status window with all unresolved conflicts. Show relative paths, available candidate sizes and timestamps, and affected Drive paths for deletion conflicts. The window receives a conflict identifier and numbered choices. Staging paths, credentials and provider IDs remain private.

Require a separate confirmation screen with the chosen path, version and overwrite or Trash consequences. Explain that resolution can run other sync work. Cancel returns to the list without writing. Review remains available when paused. Changes require the verified active two-way service, complete population and no pending recovery.

The desktop holds the setup and settings locks through explicit resolution. The engine validates the choice against current profile state under its profile lock and rechecks staged, local and remote versions before recording intent. Never replace a recorded decision. Refresh status after success or failure. Interrupted Drive restoration must finish through download-only recovery before uploads can continue.
