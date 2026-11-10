---
note_id: "20261110130000026"
created: 2026-11-10
language: en
type: note
subtype: workstream
retention: active
aliases:
  - "WS-00021"
implements:
  - "[[REQ-00026-results-are-reproducible]]"
  - "[[REQ-00020-write-the-record-of-a-run]]"
verifies:
  - "[[SC-00040-a-multi-worker-holding-check-gives-identical-records]]"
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
# WS-00021 — Spike: state counts under several TLC workers

Stage: [[stage-03-the-judge]].

## Outcome

A recorded result for risk R7 of [[domain-model]]: whether a holding TLC
check run with several workers reports the same state counts on two runs. It
decides whether the run record keeps `states_generated` for such checks.

## Scope

In:

- two judged-equivalent pass-through runs of a holding check with several
  workers, in the image of [[stage-01-the-wrapper]]

Out:

- the record's fields ([[WS-00018-the-check-command-and-the-run-record]]
  applies the result)

## Done when

- [[SC-00040-a-multi-worker-holding-check-gives-identical-records]] has been
  run; its outcome is the result.
- The result is recorded and cited in the entry work of
  [[stage-03-the-judge]].

## Notes for the executor

- [[INV-00018-two-judged-runs-give-byte-identical-records]] and assumption
  A17 of [[domain-analysis]] (trace order with several workers, inferred,
  not run).
