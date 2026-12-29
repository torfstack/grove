# Check transitive imports and report structural metrics

[GROV-127](https://torfstack.atlassian.net/browse/GROV-127) extends the [existing direct import restriction](0051-coding-checks.md) to production dependency paths. The current [transfer boundaries](0055-transfer-boundaries.md) require no exceptions.

## Blocking rule

Keep depguard for direct imports including tests. In both metrics tasks, load the production graph with the pinned Go toolchain using `go list -deps` and the task's build tags. Walk outward from internal/syncengine. Reject a path to internal/cli, internal/daemon, internal/desktop, internal/tray, github.com/spf13/cobra or github.com/wailsapp/wails, including subpackages. Report a shortest offending path. A missing engine or failed package load fails the check. Importers of the engine remain free to use presentation packages. Tests and other platforms have distinct dependency graphs.

A temporary three-package module compared this with go-arch-lint v1.19.3. Its version 3 component policy let engine use bridge and bridge use desktop. It caught the direct engine-to-desktop violation and accepted the individually permitted two-edge path. We need a reachability rule even when the intermediate package has other legitimate clients. Go already resolves the actual sources for each build. Use that graph without introducing a second architecture configuration or another installed tool.

[Regression tests](../../.github/metrics/architecture_test.go) cover direct and indirect paths, unrelated packages, package name boundaries, missing imports and a tagged-only breach. The full metrics commands on a disposable module rejected both universal violations in both builds, rejected the tagged violation only in the desktop build and passed both clean controls. No workflow job selection or coverage comparison changes.

## Advisory report

Report the three largest values per measure for production packages selected by `./...`. Count direct local imports and importers once per package pair. Count declared methods on value and pointer receivers together, including generic receivers. Count physical lines in selected Go and cgo files. These values have no failure thresholds. A widely used low-level package and a busy command entry point naturally have different dependency profiles.

At f62d222, both Linux builds had 44 methods on executor, 35 on desktop.Setup and 28 on syncengine.Service. The largest file was plan.go at 768 lines. The CLI entry point had eight local imports. The engine had six importers by default and seven with the desktop tag. Review changes in responsibility and privileges alongside these measurements.

## Trial results

These are one-off experiments on f62d222, outside the blocking rules. No code was removed on the basis of reachability or size.

| Production trial | Default | Linux desktop | Disposition |
| --- | ---: | ---: | --- |
| revive argument-limit above 5 | 26 | 26 | Review groups of related inputs. Explicit context and dependencies can be useful. |
| revive function-result-limit above 3 | 3 | 3 | All three return profile options, state, a lock and an error. Removing the lock result could hide ownership. |
| dupl at 50 tokens | 1 pair | 1 pair | Keep the [independent shutdown methods](0053-maintainability-limits.md#short-duplicate-review) and the existing 150-token limit. |
| deadcode without test roots | 72 | 34 | Build and test selection affect reachability. |
| deadcode with test roots | 6 | 2 | Inspect remaining symbols across platforms before proposing removal. |

For the revive trial, run the pinned golangci-lint with tests disabled and only those two revive rules in a temporary config. Set their arguments to [5] and [3], remove diagnostic caps and repeat with the desktop tag. For deadcode use golang.org/x/tools/cmd/deadcode@v0.49.0 with ./..., with and without -test and -tags=grove_desktop.

Four default findings with tests disappear when the desktop is included. The tagged entry point calls Setup.Activity, ConfigDir, Instance and ExportDiagnostics. The remaining two are the package-level syncengine.Run convenience function and launchdService.Close. The latter implements the macOS controller contract. A separate Darwin arm64 scan limited to the portable CLI and daemon with cgo off reported 18 functions. It omits the native tray and cannot establish macOS-wide reachability. Keep these exploratory tools outside routine CI.
