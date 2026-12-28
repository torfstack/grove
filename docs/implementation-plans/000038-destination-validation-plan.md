# Large-tree performance verification

Implement [spec 38](../spec/000038-destination-validation-design.md).

1. Profile population, idle scan, single-file updates and full name checks
   with the synthetic workload. Count durable state saves and bytes.
2. Use exact local name and kind evidence. Bound ownership writes for
   file probes and encode profile state compactly.
3. Verify interrupted groups, changed ownership, link failure, collisions,
   restart and complete offline and race checks. Repeat the timed workloads.
