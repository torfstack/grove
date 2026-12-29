# Enforce explicit checks in both Go builds

[GROV-45](https://torfstack.atlassian.net/browse/GROV-45) adopts the selective approach in the [coding guide](../CODING.md). Keep gofmt and the five existing analyzers. Add direct import restrictions, built-in shadowing checks, explained suppressions and selected gocritic checks. Run the tagged build after installing Linux dependencies. Pin actionlint and ShellCheck through mise. Leave the other candidates below as review guidance or future proposals.

## Audit at e9703cf

On Linux amd64 with Go 1.27.2 and golangci-lint 2.14.0, count each diagnostic, including multiple findings on one line. The default build omits all five Go files in `cmd/grove-desktop`. The tagged build adds two production files and three tests. Counts cover first-party packages including tests, with the runner's default generated-file handling. Dependencies are outside the target pattern.

| Check | Default | Desktop | Disposition |
| --- | ---: | ---: | --- |
| govet, unused, errcheck, ineffassign | 0 | 0 | Retain all four. |
| staticcheck | 0 | 2 | Retain. Both ST1005 reports concern the same Wails sign-in sentence. Preserve the displayed copy with a local exception. |
| depguard | 0 | 0 | Adopt direct engine import restrictions. No package moves needed. |
| nolintlint | 0 | 0 | Require named checks and reasons. |
| predeclared | 8 | 8 | Rename five copies and three close callbacks. |
| gocritic defaults | 13 | 13 | Select badCond, dupBranchBody, dupCase and offBy1. The default results include switch preferences and process exit after deferred signal cleanup. Review those separately. A duplicate-expression probe overlapped govet and staticcheck. |
| revive | 317 | 319 | Defer. 273 default reports concern exported declarations or package comments. Eight repeat built-in shadowing. |
| errorlint | 6 | 6 | Defer. In daemon cancellationOnly, matching any nested cancellation could mask a joined failure. Preserve exact checks during traversal. |
| bodyclose | 11 | 11 | Review ownership manually. For example, Drive Get transfers the response to decode, which closes it. |
| funlen | 117 | 118 | Defer the 60-line and 40-statement limits. The tagged entry point exceeds the length limit by two lines. |
| gocognit | 109 | 109 | Use scores over 30 for review. Large scenario tests such as TestCLIWorkflowHTTP merit a separate assessment before splitting them. |
| nestif | 49 | 49 | Review nesting from complexity 5. Preserve recovery ordering when extracting helpers. |
| dupl | 0 | 0 | Defer until there is a concrete duplication regression to target. |
| **Total** | **630** | **635** | Findings can overlap. |

Grove does not use Testify. Reconsider testifylint if that changes.

## Reproduce the comparison

In a disposable checkout of e9703cf, save this as `audit.yml` in the repository root. Use the same candidate set for both builds.

```yaml
version: "2"
linters:
  default: none
  enable: [govet, staticcheck, unused, errcheck, ineffassign, gocognit, funlen, nestif, dupl, revive, gocritic, predeclared, errorlint, depguard, nolintlint, bodyclose]
  settings:
    depguard:
      rules:
        engine:
          files: ["**/internal/syncengine/**"]
          deny:
            - pkg: github.com/torfstack/grove/internal/desktop
            - pkg: github.com/torfstack/grove/internal/cli
            - pkg: github.com/torfstack/grove/internal/daemon
            - pkg: github.com/torfstack/grove/internal/tray
            - pkg: github.com/wailsapp/wails
            - pkg: github.com/spf13/cobra
```

```sh
for tags in '' grove_desktop; do
  mise exec -- golangci-lint run --config audit.yml --build-tags="$tags" \
    --uniq-by-line=false --max-issues-per-linter=0 --max-same-issues=0 \
    --output.json.path="audit-$tags.json" --output.text.path=/dev/null ./...
done
```

Findings yield exit code 1. Group JSON Issues by FromLinter. For the other checks use the same checkout.

- `mise exec actionlint@1.7.9 -- actionlint -shellcheck='' -pyflakes=''` found no workflow issues. Disable optional external analyzers for consistent results across hosts.
- `find contrib tests -name '*.sh' -exec mise exec shellcheck@0.11.0 -- shellcheck -f gcc {} +` reported six warnings and seven notes across 25 scripts. Gate warnings and errors. Clarify empty CDPATH, use anonymous loop counters and explain intentional pkg-config argument splitting. Notes include fixture-specific sourcing and delayed expansion.
- ESLint 9.35.0 with the recommended JavaScript rules, module parsing and no browser globals reported 72 no-undef diagnostics across the three tracked JS files. Browser names and the packaged fixture's injected application bindings account for these. Defer a Node toolchain until the fixture environment has a maintained configuration. Reproduce with `eslint -c audit.cjs $(git ls-files '*.js')` where `audit.cjs` exports `[require("@eslint/js").configs.recommended]` with the matching package installed.

## Verification examples

In an isolated copy, directly importing Cobra in the engine, repeating both branches of a conditional, using an unexplained blanket nolint and naming a tagged desktop parameter close each failed the corresponding check. Referencing an unset shell variable and an unknown GitHub context property also failed. Remove these probes and run both lint tasks for the clean comparison.
