---
note_id: "20261031150000107"
created: 2026-10-31
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-007"
status: accepted
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-007: CI runs a cheap tier per pull request and a full tier weekly and by hand

## Decision

- A cheap tier runs per pull request: parse, typecheck, a check that PlusCal
  translations are current, simulation, and coverage.
- The full tier runs weekly and by hand, and can run on a self-hosted
  runner.
- Simulation and coverage are there to save cost as well as to find dead
  actions.
- Releases publish `dot` graphs.

## Rationale

The owner's decision, generalising apme's interim split of its gate (apme
`master` `8f3a049`,
`docs/decisions/2026/10/the-full-model-gate-runs-weekly-or-by-hand-and-a-pull-request-checks-the-runner.md`).

## Consequences

- The CI tiers are a later horizon, outside the first product
  ([[D-013-the-first-product-is-the-image-the-template-and-the-rules]]).
- Shaping the first product now: a check's `tool` and `mode` suffice for CI
  to select the cheap tier, so the manifest has no tier field; a check may
  ask for its `dot` graph so that a release can publish it
  ([[product-specification-model-directory]]).

## Sources

- Owner's plan prompt `tla-toolkit-plan-prompt.md` (iCloud Drive, read
  2026-10-31), "What I have decided", item "CI".
