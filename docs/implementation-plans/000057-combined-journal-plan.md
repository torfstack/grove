# Combine consecutive verified saves

Follow [spec 57](../spec/000057-combined-journal-design.md).

1. Check the next buffered read at completion and again before consuming it. Combine only adjacent anonymous downloads with ready, fresh observations.
2. Exercise exits before and after the combined save at a history block boundary. Test cancellation, bad bytes, expired reads and failed persistence.
3. Compare the offline storage benchmark and sync call count with issue 95. Measure separate and combined saves on the dedicated live fixture, verify local files, replacement, idle behavior and cleanup. Run the offline suite under the race detector.
