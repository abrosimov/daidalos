---
note_id: "20261110130000013"
created: 2026-11-10
language: en
type: note
subtype: workstream
retention: active
aliases:
  - "WS-00008"
implements:
  - "[[REQ-00020-write-the-record-of-a-run]]"
  - "[[REQ-00038-keep-every-expected-violations-counterexample-and-compare-it-structurally]]"
verifies:
  - "[[SC-00016-a-trace-value-outside-int64-keeps-its-value]]"
  - "[[SC-00017-a-re-serialised-counterexample-reads-as-the-same-message]]"
  - "[[INV-00034-a-kept-counterexample-must-match-the-run-structurally-unless-it-is-rewritten]]"
depends_on: []
agent: "api-designer"
status: planned
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# WS-00008 — The trace, evidence and journal schemas

Stage: [[stage-02-the-standard]].

## Outcome

The packages `<name>.trace.v0`, `<name>.evidence.v0` and `<name>.journal.v0`
exist with the messages
[[D-047-one-protobuf-family-carries-traces-evidence-vectors-and-journals]]
lists: the value, state and trace forms with a canonical form; provenance,
the kept `Counterexample` and the `RunRecord`; and the journal, which has no
writer in the first product. The definitions of the new glossary terms stand
beside the schemas.

## Scope

In:

- the three schemas and their comments
- the definitions of Value, Trace, Provenance, Counterexample, RunRecord,
  Journal and Conformance vector beside the schemas

Out:

- the vector package
  ([[WS-00016-converter-conformance-vectors-and-the-vector-schema]])
- converters and writers ([[WS-00017-outcome-readers-and-trace-converters]],
  [[WS-00018-the-check-command-and-the-run-record]],
  [[WS-00019-kept-counterexamples]])
- a `validate-trace` command (the next horizon)

## Done when

- [[SC-00016-a-trace-value-outside-int64-keeps-its-value]] and
  [[SC-00017-a-re-serialised-counterexample-reads-as-the-same-message]] hold
  with the generic protobuf tooling.
- The `RunRecord` carries at least what the section "The run record" of
  [[domain-model-judging]] requires, and apme's `CheckResult` fields map
  onto it.
- The journal's layout is the one
  [[D-047-one-protobuf-family-carries-traces-evidence-vectors-and-journals]]
  states, so that a later `validate-trace` reads it without re-layout.

## Notes for the executor

-
  [[D-046-the-trace-of-every-expected-violation-is-kept-in-the-repository-and-written-only-by-the-tool]]
  and
  [[D-047-one-protobuf-family-carries-traces-evidence-vectors-and-journals]]
  are accepted; the apme and devbox sources they cite are the samples.
- The kept file: [[domain-model-kept-counterexample]]; rules R23, R24 and
  R32: [[product-specification-counterexample-rules]].
- The journal schema is the one shaping constraint kept now for trace
  validation; see "Gaps for the owner" in [[plan]].
