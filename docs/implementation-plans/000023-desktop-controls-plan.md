# Desktop controls implementation

[Design](../spec/000023-desktop-controls-design.md)

1. Add desktop-only configuration and a settings lease around periodic attempts. Test pause at startup and during an attempt, resume and normal scheduling.
2. Serialize commands through the desktop setup lock. Verify service ownership, profile binding, login persistence, scope and permission checks.
3. Bind the window and integrated tray to the same commands. Exercise an isolated user service with a fake provider, run the Go race suite and build the tagged desktop.
