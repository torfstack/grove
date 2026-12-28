# Initial download concurrency

[Spec 42](../spec/000042-initial-media-design.md)

1. Compare serial and concurrent HTTP clients on the same simulated clock.
2. Buffer up to four adjacent small downloads from the concrete Drive client.
   Stream larger transfers normally. Leave injected providers serial by default.
3. Exercise cancellation, excessive responses, ordered recovery, offline
   checks and race detection. Record the scope of the timing comparison.
