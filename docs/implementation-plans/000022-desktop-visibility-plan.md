# Desktop visibility

Implement [spec 22](../spec/000022-desktop-visibility-design.md) with
throttled progress from existing-profile execution. Serialize updates in
the daemon loop. Validate status snapshots and clear counts at completion.
Test the plan, existing-profile downloads, blocked upload recovery, conflict
inspection and record validation. Exercise the offline and race suites.
