---
note_id: 20261022216106
created: 2026-10-22
language: en
type: note
subtype: roadmap-item
retention: active
status: planned
priority: high
roadmap: "[[plan]]"
stage_order: 5
depends_on:  - "[[full-gate-stage]]"
  - "[[distribution-stage]]"
fpf_patterns:
  - "SYSE.31"
---
# Stage 06 — The first adopters switch

## Objective

Both adopters' CI call daidalos from a release, their runners are removed,
and a decision in each records the move with its equivalence table.

## Scope

In: the imported manifests landed; one table per adopter from a release; CI
calling daidalos in both tiers; the old runners and pin files removed; a
decision in each adopter. Out: the adopters' own open questions on kept
traces; the adoption carries their present policy.

## Inputs

[[adopting-the-tool]], [[three-runners-of-one-discipline-drift-apart]].

## Checked by

- Every row of each table agrees; CI green on both tiers.
- Neither adopter holds a TLA+ runner of its own.

## Risks

The old gate was red at the chosen commit: the comparison runs at a commit
where it is green, recorded in the table. An adopter's policy over its
models is lost: it stays with the adopter as a rule over its manifest.

## Decision at entry

The commits compared; which adopter moves first.

## Entry work

Not yet written.
