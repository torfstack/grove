# Measure initial queue and storage timing

Follow [spec 55](../spec/000055-initial-storage-design.md).

1. Use a temporary test overlay to measure writer waits and compare simulated and live queue variants. Verify all content and fixture cleanup.
2. Add 101 files to the existing initial read benchmark and a focused mise command. Compare memory-backed and disk-backed runs with no network delay. Trace filesystem sync calls separately.
3. Record observations, limitations and the production recommendation. Run the offline suite and race detector.
