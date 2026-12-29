# Measure and reduce redundant verification

Follow [spec 54](../spec/000054-drive-latency-design.md).

1. Instrument the gated live test and exercise the retry counters offline.
2. Reproduce expiration behind slow media with simulated time, then sequence verification admission while retaining concurrent GETs.
3. Exercise stalls, revision changes, cancellation and retry. Compare same-fixture runs and verify replacement, idle checks and cleanup.
4. Record limitations and run the offline suite with race detection.
