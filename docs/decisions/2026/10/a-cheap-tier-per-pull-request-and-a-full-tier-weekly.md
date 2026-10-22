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

Per pull request: parse, typecheck, PlusCal currency, simulation, coverage.
Weekly and by hand, optionally on a self-hosted runner: the full tier.
Releases publish `dot` graphs.

## Consequences

- The manifest marks each check's tier; the tool runs a tier by name.
- A red cheap tier blocks a merge; a red full tier is a finding, never a
  reason to drop the check.
- Zero coverage on an action is a dead action.
- The cheap tier's budget is a two-core runner.

## Evidence

The owner's task statement of 2026-10-22, § "What I have decided".
