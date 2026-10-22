---
note_id: 20261022211010
created: 2026-10-22
language: en
type: note
subtype: decision
retention: active
aliases:
  - "D-00010"
status: accepted
supersedes: []
superseded_by: []
fpf_patterns: []
---
# D-00010 — The roadmap is high-level and each stage shapes its problem at entry

## Decision

The roadmap of daidalos is high-level: a plan note and one stage note per
stage, each fixing objective, scope, deliverable, inputs, order and what is
risked. A stage's problem card, its options and its acceptance criteria are
written when the owner opens the stage, under `problem-cards/` and
`decisions/` like every other card and decision. A stage opens only by the
owner's word, never by the completion of the one before it. The rule is
adopted from apme's decision of the same name.

## Consequences

- Stage notes carry no dates, estimates or assignments.
- A landed stage note is a record: `status`, `problem_card` and
  `options_decided_in` are the fields that move; a change of substance is a
  successor note.
- The first stage is sized to finish in one session, as the owner asked.

## Evidence

- The owner's task statement of 2026-10-22, § "What the plan must settle",
  item 7: stages with goal, deliverable, check and risk; the first small
  enough for one session.
- `abrosimov/apme` at `32563c1`, `docs/roadmaps/.vault-schema.txtpb` and
  `docs/roadmaps/workflow-vm-delivery/plan.md`, read 2026-10-22.
