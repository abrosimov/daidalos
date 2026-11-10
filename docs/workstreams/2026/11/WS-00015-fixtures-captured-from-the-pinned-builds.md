---
note_id: "20261110130000020"
created: 2026-11-10
language: en
type: note
subtype: workstream
retention: active
aliases:
  - "WS-00015"
implements:
  - "[[REQ-00019-run-declared-checks-and-judge-their-outcomes]]"
  - "[[REQ-00031-check-with-apalache-naming-a-violation-only-when-the-report-identifies-it]]"
  - "[[REQ-00012-check-proofs-with-tlaps]]"
verifies:
  - "[[SC-00030-every-tool-and-outcome-has-a-fixture-captured-from-the-pinned-build]]"
  - "[[INV-00005-an-expected-violation-is-identifiable-from-the-tools-report]]"
  - "[[INV-00006-a-violated-property-is-named-only-from-the-tools-report]]"
depends_on:
  - "[[WS-00003-verifier-dispatch-with-the-documented-defaults]]"
agent: "formal-model-writer"
status: planned
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# WS-00015 — Fixtures captured from the pinned builds

Stage: [[stage-03-the-judge]].

## Outcome

Fixtures captured from the pinned builds, before any reader is written: per
tool and per outcome, a fixture model and the exit status and report it
produced in the image — TLC's `-tool` output, `-dumpTrace json` and TTrace
files, Apalache's report and ITF, tlapm's report, SANY's and the
translator's output — and the mutation suite of the section "Quality
metrics" of [[domain-analysis]]: a violation removed, a property renamed, a
second property violated, a timeout.

## Scope

In:

- fixture models and their captured outputs, with the tools report of the
  image that produced them

Out:

- the readers and converters
  ([[WS-00017-outcome-readers-and-trace-converters]])
- fixtures for TLC coverage beyond pass-through
  ([[OQ-005-whether-a-judged-coverage-check-only-reports-or-requires-every-action-reached]])

## Done when

-
  [[SC-00030-every-tool-and-outcome-has-a-fixture-captured-from-the-pinned-build]]
  passes.
- Every message [[domain-analysis-verifier-behaviour]] quotes from source is
  confirmed by a capture or recorded as differing.

## Notes for the executor

- Ordering is the owner's: fixtures before the judge (open challenge 2 of
  [[domain-analysis]],
  [[D-049-the-first-product-is-delivered-in-four-stages-with-spikes-beside-them]]).
- Outcome vocabulary:
  [[D-028-the-expected-outcome-vocabulary-read-from-exit-code-and-report]]
  (`proposed`). Risk R2 of [[domain-analysis]]: the fixtures are rerun on
  every pin change.
