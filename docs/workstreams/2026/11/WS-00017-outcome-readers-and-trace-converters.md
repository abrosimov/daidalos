---
note_id: "20261110130000022"
created: 2026-11-10
language: en
type: note
subtype: workstream
retention: active
aliases:
  - "WS-00017"
implements:
  - "[[REQ-00019-run-declared-checks-and-judge-their-outcomes]]"
  - "[[REQ-00031-check-with-apalache-naming-a-violation-only-when-the-report-identifies-it]]"
  - "[[REQ-00012-check-proofs-with-tlaps]]"
  - "[[REQ-00037-translate-pluscal-without-touching-other-files-and-detect-stale-translations]]"
  - "[[REQ-00038-keep-every-expected-violations-counterexample-and-compare-it-structurally]]"
verifies:
  - "[[SC-00031-a-violation-among-two-listed-invariants-is-not-named]]"
  - "[[SC-00032-an-unproved-step-fails-the-judged-proof-check]]"
  - "[[INV-00005-an-expected-violation-is-identifiable-from-the-tools-report]]"
  - "[[INV-00006-a-violated-property-is-named-only-from-the-tools-report]]"
  - "[[INV-00022-a-proof-is-proved-only-with-no-failed-or-omitted-obligation]]"
depends_on:
  - "[[WS-00015-fixtures-captured-from-the-pinned-builds]]"
  - "[[WS-00016-converter-conformance-vectors-and-the-vector-schema]]"
  - "[[WS-00008-the-trace-evidence-and-journal-schemas]]"
agent: "software-engineer-go"
status: planned
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# WS-00017 — Outcome readers and trace converters

Stage: [[stage-03-the-judge]].

## Outcome

Per tool, a reader turns the pair of exit status and report into an observed
outcome — class, violated property names, state counts — from what the tool
printed and nothing else; per native trace format, a converter brings the
trace into `<name>.trace.v0` and computes its canonical form. Both are
tested against the fixtures and the conformance vectors, so that a pin
change that breaks one fails the tests.

## Scope

In:

- the outcome readers of SANY, TLC, the PlusCal comparison, Apalache and
  tlapm
- the trace converters and the canonical form

Out:

- verdicts ([[WS-00018-the-check-command-and-the-run-record]]) and kept
  comparison ([[WS-00019-kept-counterexamples]])

## Done when

- [[SC-00031-a-violation-among-two-listed-invariants-is-not-named]] and
  [[SC-00032-an-unproved-step-fails-the-judged-proof-check]] pass once
  [[WS-00018-the-check-command-and-the-run-record]] runs them.
- Every fixture of [[WS-00015-fixtures-captured-from-the-pinned-builds]] and
  every vector of
  [[WS-00016-converter-conformance-vectors-and-the-vector-schema]] passes;
  the mutation fixtures yield observed outcomes that differ from their
  declarations.

## Notes for the executor

- Readers:
  [[D-028-the-expected-outcome-vocabulary-read-from-exit-code-and-report]]
  (`proposed`), section "The outcome reader" of [[domain-model-judging]],
  [[domain-analysis-verifier-behaviour]].
- Canonical form and converters:
  [[D-047-one-protobuf-family-carries-traces-evidence-vectors-and-journals]].
