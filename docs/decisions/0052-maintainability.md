# Measure maintainability against the actual base revision

[Issue 101](https://github.com/torfstack/grove/issues/101) follows [the earlier audit](0051-coding-checks.md). At 2940fa7 on Linux amd64, the pinned Go 1.27.2 offline suite covered 81.5% of statements on a fresh run (81.4% in an earlier run). The separate tagged run covered 24.7% in cmd/grove-desktop and 71.3% in internal/desktop. Neither run measures external binaries, live Drive or other platforms. Report coverage changes for review. Small run-to-run variation and a poorly covered desktop entry point make a single percentage a poor release gate.

## Trial with golangci-lint 2.14.0

| Rule | Production in each build | Default tests | Tagged tests |
| --- | ---: | ---: | ---: |
| Cognitive complexity above 25 | 61 | 81 | 82 |
| More than 80 lines or 50 statements | 40 | 30 | 30 |
| Nested conditional complexity from 6 | 26 | 6 | 6 |
| Duplicate blocks at 150 tokens | 0 | 0 | 0 |

Run `mise exec -- golangci-lint run -c .golangci-metrics.yml ./...` on the baseline with the new config and repeat with `--build-tags=grove_desktop`. Count diagnostics by file suffix. Funlen reports one diagnostic even if both limits are exceeded. Compared to decision 0051, the tighter cognitive limit identifies more branching while the looser size and nesting limits leave room for straightforward sequential work. Keep long scenario tests visible but advisory. Reject new or worsening production violations against the base, so improvements become permanent without maintaining a list of exceptions.

## First batch and remaining risks

| Function | Cognitive score | Statement coverage | Behavior to protect |
| --- | ---: | ---: | --- |
| newFixture | 51 | 58.7% | Required flags and dispatch to the correct disposable fixture operation |
| LoadConfig | 68 | 89.1% | Strict types, path validation, interval bounds and desktop-only fields |
| BuildRestorationPlan | 32 | 87.5% | Reject changed local candidates and reappearing deletion subtrees |

Start with the command boundary. Leave these larger changes for isolated follow-ups in risk order.

1. validateJournal (150, 72.5%) needs additional corrupt-state rejection cases before changing recovery validation.
2. runLocked (184, 84.5%) needs interruption tests around journal publication and lock release.
3. runWatching (132, 86.4%) needs deterministic cancellation and polling schedules.
4. BuildTwoWayPlan (103, 88.0%) needs direction and conflict tests. Review BuildDeletionResolutionPlan (64.3%) before touching deletion behavior.

## Comparison and selective lint policy

[Decision 0053](0053-maintainability-limits.md) supersedes the production comparison after both builds reached zero.

Use a fresh Git archive of the base. This keeps comparison data tied to reviewed code without generating or editing allowances. Measure both revisions with the current configuration. Identify a function by file, receiver and name. For nested conditions rank scores within each function. This catches an additional or larger score at any rank, but cannot distinguish two branches swapping scores. The production duplicate baseline is empty, so any production duplicate fails. Compare size dimensions separately. When funlen reports statements it can hide excessive length, so also count physical declaration lines in that case.

Run the recommended ESLint rules on browser code and model the packaged fixture using the same concatenation order as the package test. Use revive for error return position, error naming, context keys and unexported results. Use errorlint for formatting errors with fmt.Errorf. Preserve intentional exact comparisons and type assertions during cancellation classification and recovery redaction. Avoid exposing a private cause when wrapping an error.

Keep bodyclose under review. Of the 11 prior findings, nine production callers hand successful responses to decode, which defers closing the body even on JSON errors. Two tests simulate non-success statuses where request closes the body before returning the error. No broad exception is needed.

## First batch results

The new behavioral tests ran against the original implementation. They detected a changed cleanup message, invalid desktop polling and a missed local hash change in isolated copies. Cognitive scores after refactoring are 10 for newFixture, 9 for LoadConfig and 10 for BuildRestorationPlan. The highest new helper scores in those groups are 14, 20 and 14 respectively.

Production findings fell from 61 to 58 for cognitive complexity, 35 to 34 for length and 39 to 38 for statements. Nesting stayed at 26 and duplication at zero. These counts separate the two size limits. Reintroducing the original functions in a disposable copy failed all five retired checks.

Coverage of LoadConfig alone fell from 92.4% after adding tests to 85.7% after extraction. The remaining function handles filesystem errors. The extracted schedule and desktop validation functions measured 91.7% and 100%. Package coverage increased across all three affected packages relative to the original baseline. Keep checking individual error paths alongside package totals.
