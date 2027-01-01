# Landscape implementation plan

**Goal** — Implement [the Landscape design](../spec/000059-landscape-design.md) in the Linux Companion.

**Architecture** — Keep status and access decisions in the existing workflows.
Use Svelte for the scene, CSS for motion and the existing navigation boundary
for transitions. No new timers or settings are needed.

**Tech stack** — Svelte 5, TypeScript, SVG, CSS, Bun and the desktop browser fixture.

## Work

- [x] Extend tests/desktop/fixture.js for verified sync states, Account loading,
  directional entry, refresh, control feedback and reduced motion. Run the
  browser fixture against the old bundle and confirm the missing behaviors.
- [x] Share the pine artwork between Home and SignIn. Animate reported activity
  and verified completion in Home.svelte and style.css. Check both themes.
- [x] Connect navigation to show() and section changes. Preserve focus and the
  existing inline spinner. Style controls and integrate the Saved fade.
- [x] Rebuild the embedded bundle, run frontend checks and all viewport cases,
  inspect screenshots, update status and prepare the PR for review.

## Review focus

Guard against false success on stale status, replay on polls, transitions on
failed Account checks, changed disabled states and clipping at large text sizes.
