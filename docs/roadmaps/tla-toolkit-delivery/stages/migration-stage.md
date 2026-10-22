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

Both repositories' CI call daidalos from a release, their runners and scripts
are removed, and a decision in each records the move with its comparison
table.

## Scope

In: the restated catalogue and manifests landed; one comparison table per
repository from a release; CI calling daidalos in both tiers; removal of
`cmd/tlam`, `internal/tlamodels`, `proto/apme/tlamodels/v1/`, `tla/scripts/`,
`tla2tools.env`; a decision in apme superseding D-00062 and one in nomos
adopting the gate. Out: apme's OQ-00032, which stays apme's; the migration
carries rival (a).

## Inputs

[[migration-of-apme-and-nomos]], [[three-runners-of-one-discipline-drift-apart]].

## Checked by

- apme: 179 agreements, packages compared, CI green on both tiers.
- nomos: 18 agreements plus the translation row, CI green.
- Neither repository holds a TLA+ runner of its own.

## Risks

The old gate was red at the chosen commit: the comparison runs at a commit
where it is green, recorded in the table. nomos's held and active policy is
lost: it stays in nomos as a rule over the manifest.

## Decision at entry

The commits compared; which repository moves first.

## Entry work

Not yet written.
