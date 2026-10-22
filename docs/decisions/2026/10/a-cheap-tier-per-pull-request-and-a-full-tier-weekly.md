---
note_id: 20261022211005
created: 2026-10-22
language: en
type: note
subtype: decision
retention: active
aliases:
  - "D-00005"
status: accepted
supersedes: []
superseded_by: []
fpf_patterns: []
---
# D-00005 — A cheap tier runs per pull request and the full tier runs weekly and by hand

## Decision

Two CI tiers. The cheap tier runs on every pull request: parse, typecheck, a
check that every PlusCal translation is current, simulation and coverage. The
full tier runs weekly and by hand, and may run on a self-hosted runner.
Simulation and coverage serve both to save cost and to find dead actions.
Releases publish `dot` graphs.

## Consequences

- The manifest marks which checks belong to which tier; the tool runs a tier
  by name.
- A red cheap tier blocks a merge; a red full tier is a finding against the
  model or the tool, never a reason to skip the check.
- Coverage of zero on an action is reported as a dead action, not as a
  warning.
- The cost ceiling of the cheap tier is a two-core hosted runner; the full
  tier is bounded only by the weekly cadence.

## Evidence

- The owner's task statement "Prompt: plan a TLA+ toolkit repository", received 2026-10-22, § "What I have decided": the points there are settled; a concern with one is raised in a sentence.
