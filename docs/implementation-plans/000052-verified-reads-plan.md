# Initial verification work

Follow [spec 52](../spec/000052-verified-reads-design.md).

1. Measure request durations separately and exercise 1,000 and 10,000 files with a local transport.
2. Test post-media ordering, overlap, bounded memory, stale responses, cancellation and retry.
3. Move the verification read into the bounded queue. Keep filesystem checks and publication serial.
4. Compare window sizes on the dedicated live fixture, assess batching, and record results and tradeoffs.
