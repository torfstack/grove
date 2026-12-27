# Linux notifications implementation

[Design](../spec/000026-linux-notifications-design.md)

1. Identify rejected grants, unavailable credentials and unauthorized Drive requests through error types. Derive grouped problem state from desktop sync attempts and the validated profile.
2. Send redacted snapshots through a bounded queue. Deliver alerts through the Freedesktop notification service and validate action signals.
3. Launch the matching desktop in a separate user unit and route second launches to status.
4. Exercise a private bus, missing services, duplicates, recurrence, dismissal, action ownership, OAuth rejection, status navigation and standalone exclusion. Run Linux checks and the race suite.
