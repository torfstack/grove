# Enforce production maintainability limits directly

[Issue 118](https://github.com/torfstack/grove/issues/118) completes [GROV-56](https://torfstack.atlassian.net/browse/GROV-56). This decision replaces the historical comparison in [decision 0052](0052-maintainability.md). The thresholds and build selection stay the same.

## Audit

Both the default and Linux `grove_desktop` scans gave these counts independently. The 65 original production functions could trigger several findings each. The final scan includes extracted helpers and the metrics tool.

| Production measure | Limit | b63983d | 71c039e |
| --- | --- | ---: | ---: |
| Cognitive complexity | At most 25 | 58 | 0 |
| Function lines | At most 80 | 34 | 0 |
| Statements | At most 50 | 38 | 0 |
| Nested conditionals | Below 6 | 26 | 0 |
| Duplicate blocks | dupl threshold of 150 tokens | 0 | 0 |
| Total | | 156 | 0 |

With no remaining exceptions, check the current checkout once per build. Every production finding fails, even if an earlier revision has the same finding. Report both size dimensions when funlen only emits a statement diagnostic for a long declaration. Keep test diagnostics advisory to preserve complete behavioral scenarios. At 71c039e the default and tagged scans reported 117 and 118 test diagnostics respectively.

In a temporary module, the old comparison accepted identical over-limit functions on both sides. The direct checks rejected excessive branching, nesting, length, statement count and duplicate blocks in production. Both builds accepted compliant production code with those examples in test files.

A separate production scan at 100 and 75 tokens found no duplicate blocks. At 50 it identified four pairs in each build. Fixture ordering and scope validation are candidates for shared helpers. The other pairs involve file fingerprints and the short shutdown sequences of two tray components. Review those responsibilities separately before lowering the threshold. A clean scan does not rule out smaller or semantically equivalent fragments.

### Short duplicate review

[GROV-124](https://torfstack.atlassian.net/browse/GROV-124) rechecked all four pairs on both Linux builds. Seeding and mutation now use one validated root-first order without changing the manifest. New and persisted changes share scope validation with separate error messages. Trash journals and deletion conflicts share the live file and folder fingerprint checks while keeping their own subtree rules.

The 50-token scan now reports one pair in each build. Bus.Close and Service.Close independently cancel their own work, close separate D-Bus connections and join their workers once. Keep the four-line methods local. A shared lifecycle would risk coupling unrelated shutdown paths. A concurrent-close test verifies independence. Both production scans remain clear at 150 tokens.

## Coverage and remaining risks

Run both [coverage tasks](../CODING.md#coverage-and-maintainability) with `GROVE_QUALITY_BASE=b63983dcf1d1277f1142d6fcad5562a74e333464` for a fresh comparison. On Linux at 71c039e, offline coverage was 82.9% and sync engine coverage was 83.4%, both up 1.3 percentage points on that run. The overlapping tagged desktop profile measured 65.5% (+1.2 points), including 24.7% in the entry point and 72.6% in the internal package.

The advisory goals remain 85% overall and 90% in the engine. Offline tests deliberately avoid live Drive, a real user service manager and a graphical session. Package totals can vary slightly and hide untested error branches. Follow up with deterministic cases for these paths.

- Inject storage failures while installing a cloud candidate and cleaning up a recovered upload. Assert that retries keep the verified evidence and never overwrite local changes.
- Exercise interrupted conflict resolution and preflight retirement across restarts. Check the journal and prior state after each failed write.
- Exercise cancellation during the Drive retry delay. The Drive package stayed near 83%, but the extracted wait helper covered only half its statements in the trial.
- Simulate a missing user manager and a service changing ownership during a desktop request. Use the isolated guest to check session startup and tray lifetimes.

## Original inventory

Each row identifies one cleanup task. Function names refer to the baseline. The grouped inventory covers all 65 functions once.

| Task | Package | Functions |
| --- | --- | --- |
| [GROV-58](https://torfstack.atlassian.net/browse/GROV-58) | cli | `newConflicts`, `newRecovery` |
| [GROV-59](https://torfstack.atlassian.net/browse/GROV-59) | fixture | `manifestPaths`, `LoadRun`, `VerifyLocal` |
| [GROV-60](https://torfstack.atlassian.net/browse/GROV-60) | fixture | `membership`, `Cleanup` |
| [GROV-61](https://torfstack.atlassian.net/browse/GROV-61) | fixture | `ApplyChanges` |
| [GROV-63](https://torfstack.atlassian.net/browse/GROV-63) | desktop | `Setup.Start`, `Setup.finish`, `Setup.Status` |
| [GROV-64](https://torfstack.atlassian.net/browse/GROV-64) | desktop | `Setup.Disconnect`, `Setup.Change` |
| [GROV-65](https://torfstack.atlassian.net/browse/GROV-65) | tray | `Reduce` |
| [GROV-66](https://torfstack.atlassian.net/browse/GROV-66) | tray | `Bus.watch`, `Service.Observe` |
| [GROV-67](https://torfstack.atlassian.net/browse/GROV-67) | tray | `parseLaunchctlJob`, `launchdService.observe` |
| [GROV-68](https://torfstack.atlassian.net/browse/GROV-68) | tray | `parseLaunchAgent`, `readPlistValue` |
| [GROV-69](https://torfstack.atlassian.net/browse/GROV-69) | tray | `Run` |
| [GROV-71](https://torfstack.atlassian.net/browse/GROV-71) | syncengine | `validateJournal` |
| [GROV-72](https://torfstack.atlassian.net/browse/GROV-72) | syncengine | `validateUploadJournal` |
| [GROV-73](https://torfstack.atlassian.net/browse/GROV-73) | syncengine | `readState`, `validateState` |
| [GROV-74](https://torfstack.atlassian.net/browse/GROV-74) | syncengine | `validateConflicts`, `validateDeletionConflict`, `journalAllowsConflicts` |
| [GROV-76](https://torfstack.atlassian.net/browse/GROV-76) | syncengine | `compileIgnore`, `Service.PreviewIgnore` |
| [GROV-77](https://torfstack.atlassian.net/browse/GROV-77) | syncengine | `walkLocal`, `discoverSelectionFolders` |
| [GROV-78](https://torfstack.atlassian.net/browse/GROV-78) | syncengine | `scanRemote`, `Service.CheckRemoteChanges` |
| [GROV-79](https://torfstack.atlassian.net/browse/GROV-79) | syncengine | `BuildPlan` |
| [GROV-80](https://torfstack.atlassian.net/browse/GROV-80) | syncengine | `BuildTwoWayPlan`, `sameTrashBaseline` |
| [GROV-82](https://torfstack.atlassian.net/browse/GROV-82) | syncengine | `executor.recordConflict`, `executor.captureCompetingRevision` |
| [GROV-83](https://torfstack.atlassian.net/browse/GROV-83) | syncengine | `Service.resolveConflict` |
| [GROV-84](https://torfstack.atlassian.net/browse/GROV-84) | syncengine | `executor.resolveConflictOperation`, `executor.installCloudCandidate` |
| [GROV-86](https://torfstack.atlassian.net/browse/GROV-86) | syncengine | `executor.execute` |
| [GROV-87](https://torfstack.atlassian.net/browse/GROV-87) | syncengine | `executor.stageUpload`, `executor.upload` |
| [GROV-88](https://torfstack.atlassian.net/browse/GROV-88) | syncengine | `executor.trash`, `executor.recoverTrash` |
| [GROV-90](https://torfstack.atlassian.net/browse/GROV-90) | syncengine | `reserveDestination`, `acquireExportDestination` |
| [GROV-91](https://torfstack.atlassian.net/browse/GROV-91) | syncengine | `inspectRecoveryState`, `Service.RetryRecovery`, `exportRecoveryStage` |
| [GROV-92](https://torfstack.atlassian.net/browse/GROV-92) | syncengine | `executor.recoverMove`, `executor.recoverReplace` |
| [GROV-93](https://torfstack.atlassian.net/browse/GROV-93) | syncengine | `executor.recoverUpload`, `executor.recoverPreSend`, `executor.finishRecoveredUpdate` |
| [GROV-94](https://torfstack.atlassian.net/browse/GROV-94) | syncengine | `executor.recover` |
| [GROV-95](https://torfstack.atlassian.net/browse/GROV-95) | syncengine | `runLocked` |
| [GROV-97](https://torfstack.atlassian.net/browse/GROV-97) | daemon | `awaitDesktop`, `validRecord` |
| [GROV-98](https://torfstack.atlassian.net/browse/GROV-98) | daemon | `Run` |
| [GROV-99](https://torfstack.atlassian.net/browse/GROV-99) | daemon | `runWatching` |
| [GROV-101](https://torfstack.atlassian.net/browse/GROV-101) | auth | `Flow.Authorize` |
| [GROV-102](https://torfstack.atlassian.net/browse/GROV-102) | drive | `Client.request` |
