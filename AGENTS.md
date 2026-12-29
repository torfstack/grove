# Working on Grove

## Session workflow

- Read `docs/STATUS.md`, `docs/ROADMAP.md`, and relevant design and decision records.
- Inspect the working tree before editing; preserve unrelated user changes.
- Work on a bounded task with clear completion criteria.
- Run checks appropriate to the change and report actual results and limitations.
- Update `docs/STATUS.md` before ending substantive work. Update affected product,
  architecture, roadmap, and decision documents when their contents change.
- Record consequential choices in `docs/decisions/`; distinguish agreed decisions
  from proposals and open questions.
- Store requirements and design specs in `docs/spec/`. Assign each new spec the
  next unused six-digit counter, starting at `000001`, followed by a descriptive
  name. Keep existing numbers stable.
- Store implementation plans in `docs/implementation-plans/` and reuse the
  corresponding spec's number: `docs/spec/000001-auth-design.md` pairs with
  `docs/implementation-plans/000001-auth-plan.md`. Link each plan to its spec.
  Creating a plan does not advance the spec counter. These conventions override
  skill defaults for document paths and date-based filenames.

## Release compatibility

- Release status: `pre-release` (zero deployed users).
- While `pre-release`, backward compatibility with earlier Grove releases and
  migration support are not required. Preserve current-run data safety and
  interruption recovery.
- The switch is this release-status line: change `pre-release` to `live` when
  Grove has deployed users. An explicit user instruction that Grove is live also
  activates this policy; update this line and `docs/STATUS.md` in that session.
- Once `live`, account for existing profiles, configuration, and persisted state
  when changing formats or behavior; design and verify necessary migrations.

## Development

Follow the [coding and review guide](docs/CODING.md).

- Use Go. Keep development tools pinned in `mise.toml`; use the same versions in CI.
- Keep code comments sparse. Prefer readable names and small, straightforward
  functions. Comment only when explaining a non-obvious reason or constraint
  materially helps the reader; do not narrate what the code already expresses.
- Deliver Linux first while keeping platform-specific behavior behind boundaries.
- Share the sync engine between `grove` and `groved`.
- Prefer deterministic tests for sync planning and failure recovery.
- For Go changes, run `mise run fmt`, `mise run lint`, and `mise run test`.
  Use `mise run test-race` where concurrency is involved and supported.
  Keep `.golangci.yml`'s linter list explicit; preserve gofmt as the formatter.
  Check errors that affect behavior; explicitly discard only best-effort errors.
- Run `mise run metrics` for Go changes and `mise run metrics-desktop` for the
  Linux desktop. Both checks reject production limit violations and forbidden
  engine dependency paths. Test diagnostics and structural rankings are advisory.
  Extract meaningful responsibilities. Never split code just for a score.
- Preserve behavioral tests and assertions. Never weaken a quality gate to land
  a feature. Changes to thresholds, baselines, exclusions or check selection need
  a separately scoped review. Justify any suppression at the affected statement.
- Live Drive tests must be explicitly enabled and use the dedicated test profile,
  disposable local directories, and fixture-owned remote data.
- Keep credentials, tokens, generated Drive IDs, and synced data out of Git and
  logs. Do not print token contents during inspection.
- Never infer that a missing or incomplete remote listing authorizes deletion.
- Do not allow concurrent writers for the same sync profile.

## Implementation task workflow

For implementation tasks, follow this sequence unless the user narrows the task.

1. Create a GitHub issue for the work, or use the existing tracking issue.
2. Create a dedicated branch from the intended base.
3. Implement and verify the change.
4. Open a pull request linked to the issue.
5. Obtain one completed Codex review, address valid findings, and verify
   fresh CI on the final head.
6. Merge the verified PR with the user's authorization.

## Pull request feedback

- Use one completed Codex review per non-draft PR targeting `main`. If no
  review is underway or complete, comment `@codex review` once. Keep the user informed while the
  initial review and CI run.
- Retrieve that review's summary, inline comments, and review threads through
  GitHub. Verify a completed review or an explicit clean result from the
  Codex integration. Acknowledgment alone does not count. Record the reviewed commit and assess findings
  against the current code.
- Assess each finding against the code, requirements, and agreed scope. Fix
  valid findings with appropriate verification; explain why any suggestion is
  declined or deferred. Do not apply suggestions blindly.
- Push fixes within the authorized PR work and wait for fresh CI. Do not request
  or wait for another Codex review of those fixes unless the user explicitly
  asks. A skipped, pending, or rate-limited follow-up review does not block
  completion once CI passes and the original findings are addressed.
- If the initial review is skipped, unavailable, or stalled, investigate and
  report the limitation explicitly. Record unresolved findings and the next step
  in `docs/STATUS.md` so another session can continue.
- Summarize review outcomes to the user. Posting replies or resolving GitHub
  threads requires authorization to communicate there; merging requires explicit
  user authorization.

## Review guidelines

- Prioritize data loss, incorrect sync direction, concurrent writers, and
  broken recovery after interruption. Check incomplete Drive listings and
  ambiguous writes against the sync safety rules above.
- Check OAuth state, PKCE, callback handling, scope validation, token locking,
  refresh persistence and credential redaction. Avoid forwarding credentials
  on redirects. Preserve the previous token on failed authorization.
- Flag actionable regressions and missing behavioral tests. Respect the
  release compatibility policy. Avoid cosmetic requests for comments.
