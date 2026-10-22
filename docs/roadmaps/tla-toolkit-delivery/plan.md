---
note_id: 20261022216001
created: 2026-10-22
language: en
type: note
subtype: plan
retention: active
roadmap_name: tla-toolkit-delivery
fpf_patterns:
  - "C.22.2"
  - "SYSE.31"
---
# Plan — Delivering the TLA+ toolkit

The stages that take [[tla-toolkit]] to a tool through which apme's and
nomos's gates report today's results, check for check. Each stage note fixes
objective, scope, deliverable, inputs, order, how the result is checked and
what is risked; its card, options and acceptance criteria are written when
the owner opens it ([[the-roadmap-is-high-level-and-each-stage-shapes-its-problem-at-entry]]).
The project card is [[three-runners-of-one-discipline-drift-apart]].

| Order | Stage | Depends on | Parallel with | Status |
| --- | --- | --- | --- | --- |
| 1 | [[standard-and-schema-stage]] | the owner's word | — | planned |
| 2 | [[cheap-tier-stage]] | the schema | — | planned |
| 3 | [[check-and-judge-stage]] | the cheap tier | — | planned |
| 4 | [[gate-and-performance-stage]] | checks judged | distribution | planned |
| 4 | [[distribution-stage]] | checks judged | gate and performance | planned |
| 5 | [[migration-stage]] | both stages 4 | — | planned |

The schema comes first because the restated catalogues are what every later
stage is checked against. The cheap tier precedes the checks because pull
requests wait on it and it exercises pins, `doctor` and every adapter but
the two checkers. Performance and distribution are independent; the
migration runs its comparison from the image and the package.

A stage opens by the owner's word. Opening it writes the stage's card where
none exists, a decision over the options the stage note names, and the
acceptance criteria; `status` moves to `in-progress`. It closes when the
criteria are met and the owner says so.

## Evidence

The owner's task statement of 2026-10-22, items 7 and "How to work"; the
owner's words of 2026-10-22 that the plan is the first phase.
