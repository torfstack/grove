# Contributing to Grove

Start with the [Go review guide](https://go.dev/wiki/CodeReviewComments) for naming, contexts and control flow. Use the following conventions when a change touches sync or desktop behavior.

## What to look for in review

- Name the fact you know. A missing entry in a partial page is different from a confirmed deletion. Use names such as `listingComplete` and `remoteID`. Keep short names local and pass `ctx` first through cancellable operations.
- Keep the successful path readable with early returns. Extract a helper around a decision that can be named and tested independently. Keep the sequence of durable writes visible in its caller. If extracting a helper hides when recovery becomes possible, reconsider the split. Explain that constraint in a comment when the code alone cannot.
- Keep sync policy in `internal/syncengine`. CLI, daemon and desktop translate requests and display outcomes. A Wails handler should call shared Go logic. JavaScript should render the result without deciding which file wins a conflict. Keep Linux primitives behind platform files with an explicit unsupported path, as in [privatefs](../internal/privatefs).
- Check errors that change the outcome. In [record publication](../internal/privatefs/record.go), a directory sync failure after rename means the replacement may be visible. Return the error and preserve recovery evidence. A deferred attempt to remove the already renamed temporary path can explicitly discard its error. Use `%w` when callers should inspect a cause and `errors.Is` or `errors.As` for wrapped errors. Keep secrets and Drive identifiers out of messages.
- Test decisions with a fixed local tree and fake Drive responses. For a partial listing, assert that the local file survives. For interrupted publication, inject a failure at the boundary, reopen the profile and verify both contents and recovery state. Coordinate writers with channels or locks instead of sleeps. Run race tests for concurrency changes. Follow [testbed isolation](TESTBED.md) for live checks.

## Choosing an enforcement model

| Approach | Upstream precedent | Trade-off for Grove |
| --- | --- | --- |
| Keep the five existing analyzers and review the rest | [Go review guidance](https://go.dev/wiki/CodeReviewComments) gives reviewers a shared vocabulary | Low maintenance, but reviewers must repeatedly check import boundaries. |
| Select specific checks and package rules | [rclone](https://github.com/rclone/rclone/blob/b4c8d8d09880f772cb719d3685d5f2bb628cdd2e/.golangci.yml) selects individual gocritic and revive rules. [restic](https://github.com/restic/restic/blob/eba42dac704a9731a134ac915a2b21b7bfb8faae/.golangci.yml) restricts imports around its backends with depguard. | Fits Grove's explicit list. Each new rule needs an example of a defect it can prevent. |
| Enable broadly and maintain exclusions | [Syncthing](https://github.com/syncthing/syncthing/blob/522e0171184e370dd85feebee9b58508930052be/.golangci.yml) enables all then disables checks including funlen, gocognit and nestif. | Finds new checks on upgrades, but also changes policy implicitly and conflicts with Grove's explicit list. |

Grove uses the second approach. Audit both build configurations before adopting rules. Treat long functions, nesting and duplication as prompts to inspect responsibility and recovery ordering. A numeric score alone cannot tell whether two similar cleanup paths have the same safety requirements.

## Exceptions

Fix the underlying issue first. For a demonstrated false positive, scope a `//nolint:rule` directive to the affected statement and explain the invariant that makes it safe. Reviewers should ask for a regression test when behavior is at stake. Avoid package-wide silencing and revisit exceptions when upgrading tools.

## Local and CI checks

Run `mise run clean -- --dry-run` to preview cleanup after builds and guest tests.
Run `mise run clean` to clear the active Go build cache **across projects** and
remove unused local Grove test and packaging image tags. The next build will
recompile dependencies. Go modules, containers, volumes and Docker builder
cache are preserved, so shared layers can still occupy space. Run between
builds. Docker is optional and only Unix socket endpoints are eligible.

Run `mise install` and use the pinned tasks from the repository root. CI skips the Linux job for Markdown-only changes.

- `mise run fmt` applies gofmt. CI rejects a formatting diff.
- `mise run lint` runs the [Go allowlist](../.golangci.yml) including tests. It checks errors, assignments, unused code, suspicious conditions, built-in shadowing and suppressions. The engine cannot directly import the desktop, tray, CLI, daemon, Cobra or Wails. Both metrics tasks also check indirect production dependencies.
- The same task checks Actions workflow syntax and expressions with actionlint and runs ShellCheck at warning severity or higher on `.sh` files under `contrib` and `tests`. ESLint checks the Svelte and TypeScript sources, browser fixture and packaged test driver. Svelte Check rejects warnings and type errors. Bun is pinned in mise and dependencies are locked in `frontend/bun.lock`. Inline workflow scripts still need review.
- On Linux with GTK 4 and WebKitGTK 6 development packages, run `mise run lint-desktop` and `mise run test-desktop`. The regular Go build omits the Wails entry point and session code.
- Run `mise run test` and, for concurrency, `mise run test-race`. Use `mise run test-ci` for workflow changes.

See the [audit and decision](decisions/0051-coding-checks.md) for rule selection and examples.

## Coverage and maintainability

Run `mise run coverage` for offline Go tests. On Linux with Wails development packages, `mise run coverage-desktop` measures only the tagged entry point and internal desktop package. The two profiles overlap. Read them separately with `mise exec -- go tool cover -func=coverage.out` or `mise exec -- go tool cover -func=coverage-desktop.out`. Use `-html=coverage.out -o coverage.html` for line-level inspection.

CI compares both profiles against fresh runs of the base and publishes statement-weighted package totals, percentage point changes and functions with zero coverage in the job summary. Local coverage skips the comparison by default. To reproduce it, set `GROVE_QUALITY_BASE` to a full commit SHA before running the tasks. An unavailable delta appears as `n/a`. Investigate losses against the changed paths and check the extracted helpers. A percentage alone cannot verify crash safety.

Run `mise run metrics` and, with Linux dependencies, `mise run metrics-desktop`. Both commands use Python 3.12 or newer and the pinned golangci-lint on the current checkout. They work without Git history. See the [audit and enforcement decision](decisions/0053-maintainability-limits.md).

- Keep production functions at or below 25 cognitive complexity, 80 lines and 50 statements. Keep nested conditional complexity below 6 and avoid duplicate blocks at the 150-token threshold.
- Every production finding fails CI, including findings in new helpers. Use the reported path and line to locate the code. Extract responsibilities that can be named and tested independently.
- Keep presentation and daemon dependencies out of the entire production engine import graph. The [architecture check](decisions/0056-architecture-checks.md) prints a failing path. Move shared logic below the engine or pass dependencies from its caller.
- The structure table ranks local imports and importers, declared receiver methods and physical file lines. It is advisory. Review responsibility and state ownership before splitting a package.
- Test metrics are advisory. Preserve readable scenarios and failure assertions. Never weaken limits or tests to make a change pass.
