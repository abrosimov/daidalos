---
note_id: "20261110130000025"
created: 2026-11-10
language: en
type: note
subtype: workstream
retention: active
aliases:
  - "WS-00020"
implements:
  - "[[REQ-00019-run-declared-checks-and-judge-their-outcomes]]"
verifies:
  - "[[SC-00039-a-witness-check-that-declares-a-projection-writes-a-vector]]"
  - "[[INV-00011-a-judged-run-writes-only-under-the-scratch-directory]]"
depends_on:
  - "[[WS-00016-converter-conformance-vectors-and-the-vector-schema]]"
  - "[[WS-00018-the-check-command-and-the-run-record]]"
agent: "software-engineer-go"
status: planned
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# WS-00020 — Vectors from witness checks

Stage: [[stage-03-the-judge]].

## Outcome

A witness check that declares `project` writes a `Vector` from its trace:
the named event variable gives each step's event, the named observation
variable its observation, and the hidden variables are left out. The
template's witness declares `project`.

## Scope

In:

- the vector writer
- the `project` declaration of the template's witness

Out:

- the projection to nomos's vocabulary and the membership check, which are
  nomos's
  ([[D-047-one-protobuf-family-carries-traces-evidence-vectors-and-journals]])
- keeping vectors in the repository

## Done when

- [[SC-00039-a-witness-check-that-declares-a-projection-writes-a-vector]]
  passes; a run of the template writes its vector under `.build/`.

## Notes for the executor

- [[D-047-one-protobuf-family-carries-traces-evidence-vectors-and-journals]]
  closes gap G7 of [[domain-analysis-model-walkthrough]] with this option.
- No requirement names the vector; see "Gaps for the owner" in [[plan]].
  [[INV-00011-a-judged-run-writes-only-under-the-scratch-directory]]
  confines the file to `.build/`.
