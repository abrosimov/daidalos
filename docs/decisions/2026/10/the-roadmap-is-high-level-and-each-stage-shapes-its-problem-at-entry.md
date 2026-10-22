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

A plan note and one stage note per stage fix objective, scope, deliverable,
inputs, order, how the result is checked and what is risked. The stage's
problem card, options and acceptance criteria are written when the owner
opens it. A stage opens only by the owner's word. Adopted from apme's
decision of the same name.

## Consequences

- No dates, estimates or assignments in stage notes.
- A landed stage note moves only `status`, `problem_card` and
  `options_decided_in`; a change of substance is a successor.
- The first stage fits one session.

## Evidence

The owner's task statement of 2026-10-22, item 7 of "What the plan must
settle"; apme `docs/roadmaps/.vault-schema.txtpb` at `32563c1`.
