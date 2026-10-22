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

This is the overview note of the `tla-toolkit-delivery` roadmap: the stages
that take the concept package [[tla-toolkit]], work in progress until the
owner releases it, to a tool through which apme's and nomos's gates report
the same results as today, check for check. The roadmap is high-level by
decision ([[the-roadmap-is-high-level-and-each-stage-shapes-its-problem-at-entry]]):
each stage note fixes objective, scope, deliverable, inputs, order, how its
result is checked and what it risks, and writes its problem card, options
and acceptance criteria when the owner opens it. The first stage is sized to
finish in one session, as the owner asked.

## Problem card

The project-level card is [[three-runners-of-one-discipline-drift-apart]]
(PC-00001); its acceptance probe is the migration's criterion. The two other
cards, [[a-full-gate-costs-more-than-a-runner-can-carry]] (PC-00002) and
[[a-check-that-passes-for-the-wrong-reason]] (PC-00003), are carried by the
stages that name them.

## Stages

| Order | Stage | Depends on | Parallel with | Status |
| --- | --- | --- | --- | --- |
| 1 | [[standard-and-schema-stage]] | the owner's word on the `wip` concept | — | planned |
| 2 | [[cheap-tier-stage]] | the schema | — | planned |
| 3 | [[check-and-judge-stage]] | the cheap tier's adapters and pins | — | planned |
| 4 | [[gate-and-performance-stage]] | checks judged | the distribution stage | planned |
| 4 | [[distribution-stage]] | checks judged | the gate and performance stage | planned |
| 5 | [[migration-stage]] | the full gate reproduced; a release | — | planned |

The order encodes three choices. The schema comes first because the
restatement of both catalogues is the one artefact every later stage is
checked against. The cheap tier comes before the checks because it is the
tier pull requests wait on and it exercises the pins, `doctor` and every
adapter but the two checkers. Performance and distribution share an order
because the induction-step work needs no image and the image needs no
batching; the migration waits on both because the comparison is run from
the image and from the package.

## How a stage opens and closes

A stage opens by the owner's word, never by the completion of the one
before it. Opening it produces, before any deliverable work: a problem card
under `problem-cards/` naming the stage's entity of concern and acceptance
probe where the stage does not already carry one; a decision note comparing
the options the stage note names; and the acceptance criteria the stage is
judged by, in the stage note. The stage note's `status` moves to
`in-progress`, and `problem_card` and `options_decided_in` are filled. A
stage closes when its acceptance criteria are met and the owner says so;
the stage note records where each criterion was met and moves to `done`.

Stage notes are records like every other note: once landed, a change of
substance is a successor note, and `status` is the one field that moves.

## Evidence

- Owner's task statement of 2026-10-22, § "What the plan must settle",
  item 7, and § "How to work".
- Owner's dialogue of 2026-10-22 (Russian, not transcribed): the plan is
  the first phase of daidalos; the goal is a tool that runs the model
  checkers and verifiers against an arbitrary directory.
