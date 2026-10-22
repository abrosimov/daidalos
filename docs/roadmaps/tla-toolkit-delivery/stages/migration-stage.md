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
depends_on:  - "[[gate-and-performance-stage]]"
  - "[[distribution-stage]]"
fpf_patterns:
  - "C.22.2"
---
# Stage 06 — apme and nomos move onto the tool

## Objective

At the end of this stage apme's and nomos's CI call daidalos from a
release, their own runners and scripts are removed, and a decision in each
repository records the move with the comparison table as its evidence.

## Scope

In:

- the restated catalogue and manifests landed in each repository
- the comparison tables produced from a release, one per repository
- the CI workflows of both repositories calling daidalos in both tiers
- removal of `cmd/tlam`, `internal/tlamodels`,
  `proto/apme/tlamodels/v1/`, `tla/scripts/`, `tla2tools.env`
- a decision in apme superseding D-00062 and a decision in nomos adopting
  the gate

Out:

- answering apme's OQ-00032: it stays apme's; the migration carries rival
  (a) until the owner decides

## Deliverable

Two pull requests, one per repository, each with its comparison table.

## Inputs from the concept

[[migration-of-apme-and-nomos]]; [[three-runners-of-one-discipline-drift-apart]].

## Ordering

Waits on the performance stage and the distribution stage. Nothing waits on
it; the concept is released after it.

## How the result is checked

- apme: 179 agreements in the table, kept packages compared, CI green on
  both tiers from the release.
- nomos: eighteen agreements plus the translation row, CI green.
- Neither repository contains a TLA+ runner of its own.

## What it risks

- The comparison agrees but the repositories' gates were red at the chosen
  commit. Mitigation: the comparison is run at a commit where the old
  runner is green, recorded in the table.
- nomos's held/active policy is lost in the move. Mitigation: it stays in
  nomos as a rule over the manifest, as [[migration-of-apme-and-nomos]]
  states.

## Entry work

Not yet written. At entry: the commits the comparison uses, and the order
in which the two repositories move.

## Completion evidence at roadmap level

The two pull requests merged with their tables; the owner has the word.

## Evidence

- apme `docs/problem-cards/PC-00012/` at `32563c1`: the acceptance probe.
- Owner's task statement of 2026-10-22, § "Migration".
