---
note_id: "20261110130000019"
created: 2026-11-10
language: en
type: note
subtype: workstream
retention: active
aliases:
  - "WS-00014"
implements:
  - "[[REQ-00010-simulate-with-apalache]]"
  - "[[REQ-00026-results-are-reproducible]]"
verifies:
  - "[[SC-00029-two-apalache-simulations-with-one-seed-explore-the-same-runs]]"
  - "[[INV-00018-two-judged-runs-give-byte-identical-records]]"
depends_on:
  - "[[WS-00002-the-linux-amd64-image-and-the-taskfile]]"
agent: "formal-model-writer"
status: planned
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# WS-00014 — Spike: a seed for Apalache simulate

Stage: [[stage-02-the-standard]].

## Outcome

A recorded result for risk R8 of [[domain-model]]: whether the pinned
Apalache `simulate` takes a seed and whether two runs with the same one
explore the same runs. It decides whether an Apalache simulate check may
enter the template and whether its options require a seed, as TLC simulate's
do.

## Scope

In:

- runs of Apalache `simulate` in the image of [[stage-01-the-wrapper]], and
  a reading of the pinned version's options

Out:

- the schema change, if any ([[WS-00007-the-manifest-schema-model-v0]]), and
  the template ([[WS-00012-the-template-with-its-manifest]])

## Done when

- [[SC-00029-two-apalache-simulations-with-one-seed-explore-the-same-runs]]
  has been run; its outcome is the result.
- The result is recorded and cited in the entry work of
  [[stage-02-the-standard]].

## Notes for the executor

- Option tables:
  [[D-038-a-check-carries-exactly-the-options-of-its-tool-and-mode]]
  (`proposed`) requires a seed for TLC `SIMULATE` only.
- Simulation with Apalache: [[REQ-00010-simulate-with-apalache]].
