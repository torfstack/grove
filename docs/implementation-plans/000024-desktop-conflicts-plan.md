# Desktop conflict resolution

[Design](../spec/000024-desktop-conflicts-design.md)

1. Share candidate presentation with the CLI and check explicit side and ordinal against the current conflict under lock.
2. Expose a private-profile review list and confirmed action using the existing desktop service guards and sync engine.
3. Add review, confirmation and cancellation to the window. Refresh status and offer download recovery after interrupted restoration.
4. Exercise stale inputs, multiple candidates, pause, cancellation, interruption and recovery with a fake provider. Run the Go suite, race checks and tagged Linux build.
