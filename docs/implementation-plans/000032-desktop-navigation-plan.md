# Desktop navigation plan

Implement [spec 000032](../spec/000032-desktop-navigation-design.md).

1. Move top-level navigation to a shared header and manage focus on page
   changes. Retain the current bridge operations and setup steps.
2. Derive a status summary from verified service ownership and the last
   observation. Separate pending work, outcomes and recovery controls.
3. Group settings, adapt layouts to narrow windows and test the embedded
   assets against a simulated Wails bridge.
4. Verify the Linux build, first-run window, dashboard, tray and systemd
   tests with isolated desktop state.
