---
note_id: "20261110130000021"
created: 2026-11-10
language: en
type: note
subtype: workstream
retention: active
aliases:
  - "WS-00016"
implements:
  - "[[REQ-00019-run-declared-checks-and-judge-their-outcomes]]"
  - "[[REQ-00038-keep-every-expected-violations-counterexample-and-compare-it-structurally]]"
verifies:
  - "[[SC-00016-a-trace-value-outside-int64-keeps-its-value]]"
  - "[[INV-00034-a-kept-counterexample-must-match-the-run-structurally-unless-it-is-rewritten]]"
depends_on:
  - "[[WS-00015-fixtures-captured-from-the-pinned-builds]]"
  - "[[WS-00008-the-trace-evidence-and-journal-schemas]]"
agent: "api-designer"
status: planned
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# WS-00016 — Converter conformance vectors and the vector schema

Stage: [[stage-03-the-judge]].

## Outcome

Conformance vectors "document → message" for each converter
[[D-047-one-protobuf-family-carries-traces-evidence-vectors-and-journals]]
names — TLC `-tool` output, TLC `-dumpTrace json`, TLC TTrace, Apalache ITF,
the tlapm report — built from the captured fixtures; and the package
`<name>.vector.v0`, without nomos's vocabulary.

## Scope

In:

- the conformance vectors, one set per converter
- the vector schema

Out:

- a converter for TLC's `-coverage` report while
  [[OQ-005-whether-a-judged-coverage-check-only-reports-or-requires-every-action-reached]]
  is open
- the Go converters ([[WS-00017-outcome-readers-and-trace-converters]]) and
  the vector writer ([[WS-00020-vectors-from-witness-checks]])

## Done when

- Every document of the vectors is a capture of
  [[WS-00015-fixtures-captured-from-the-pinned-builds]] or is marked as
  constructed; every expected message reads into its schema with no unknown
  key.
- The vectors include the case of
  [[SC-00016-a-trace-value-outside-int64-keeps-its-value]] for each
  converter that can meet it.

## Notes for the executor

- Sample: devbox-setup's `itf.proto` and `itf_vectors.txtpb`, as cited in
  [[D-047-one-protobuf-family-carries-traces-evidence-vectors-and-journals]].
- Ownership: the packages and converters are this repository's; nomos's
  vocabulary stays nomos's
  ([[D-047-one-protobuf-family-carries-traces-evidence-vectors-and-journals]]).
