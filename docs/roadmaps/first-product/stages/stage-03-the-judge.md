---
note_id: "20261110130000004"
created: 2026-11-10
language: en
type: note
subtype: roadmap-item
retention: active
status: in-progress
priority: medium
roadmap: "[[plan]]"
stage_order: 3
depends_on:
  - "[[stage-02-the-standard]]"
problem_card:
options_decided_in: "[[D-049-the-first-product-is-delivered-in-four-stages-with-spikes-beside-them]]"
fpf_patterns: []
authorship: agent
assistant: claude-fable-5-1
---
# Stage 03 — The judge

## Objective

Every declared check runs and is judged against its declared outcome, a run
leaves a reproducible record, every expected violation's counterexample is
kept and compared structurally, and a witness check can write a vector.

## Scope

In:

- fixtures captured from the pinned builds, before any reader
- converter conformance vectors and the schema `<name>.vector.v0`
- outcome readers and trace converters
- `check` and the run record `<name>.evidence.v0.RunRecord`
- kept counterexamples under
  [[D-046-the-trace-of-every-expected-violation-is-kept-in-the-repository-and-written-only-by-the-tool]],
  the zero-state rule included
- `vector` as the option `project` of a witness check
- the spike on state counts under several TLC workers

Out:

- a judged coverage check
  ([[OQ-005-whether-a-judged-coverage-check-only-reports-or-requires-every-action-reached]],
  [[D-048-a-judged-coverage-check-has-no-exception-list-and-the-configuration-defines-the-scenario]])
- `validate-trace` and a writer of the journal
  ([[D-047-one-protobuf-family-carries-traces-evidence-vectors-and-journals]])
- `linux/arm64` and publication ([[stage-04-the-release]])

## Deliverable

An image of the same form, adding `check` and `--update-kept`; the template
validates and every one of its checks passes on `linux/amd64`. Work streams:
[[WS-00015-fixtures-captured-from-the-pinned-builds]],
[[WS-00016-converter-conformance-vectors-and-the-vector-schema]],
[[WS-00017-outcome-readers-and-trace-converters]],
[[WS-00018-the-check-command-and-the-run-record]],
[[WS-00019-kept-counterexamples]], [[WS-00020-vectors-from-witness-checks]];
spike [[WS-00021-spike-state-counts-under-several-tlc-workers]].

## Inputs from the concept

- [[domain-model-judging]] — the JudgedRun aggregate, the outcome reader and
  the run record
- [[domain-model-kept-counterexample]] — the KeptCounterexample aggregate
- [[product-specification-counterexample-rules]] — rules R23, R24 and R32
- [[domain-analysis-verifier-behaviour]] — what each tool reports

## Ordering

Waits on [[stage-02-the-standard]]. Within the stage, the fixtures
[[WS-00015-fixtures-captured-from-the-pinned-builds]] land before any reader
is written
([[D-049-the-first-product-is-delivered-in-four-stages-with-spikes-beside-them]]).
The spike [[WS-00021-spike-state-counts-under-several-tlc-workers]] runs
beside it and must have its result before the run record is fixed.
[[stage-04-the-release]] waits on it.

## Entry work

Not yet written: the owner writes it when opening the stage. Known now:

- Proposed decisions the stage rests on:
  [[D-019-held-and-active-are-declared-per-model]],
  [[D-028-the-expected-outcome-vocabulary-read-from-exit-code-and-report]],
  [[D-038-a-check-carries-exactly-the-options-of-its-tool-and-mode]],
  [[D-039-a-missing-or-unowned-kept-counterexample-is-a-failure]],
  [[D-040-a-judged-run-starts-only-on-a-valid-model-and-runs-on-a-snapshot]].
- The fixtures of [[WS-00015-fixtures-captured-from-the-pinned-builds]]
  before the readers of [[WS-00017-outcome-readers-and-trace-converters]].
- The result of the spike
  [[WS-00021-spike-state-counts-under-several-tlc-workers]] before the run
  record's fields are fixed.

## Completion evidence at roadmap level

- Every work stream of the stage is done.
- The template's full judged run passes and two runs give byte-identical
  records on `linux/amd64`.
- The owner's word that the stage is handed over.

## Evidence

- The owner's brief of 2026-11-10, relayed through this session, fixing the
  four stages, their content and the spikes (recorded as
  [[D-049-the-first-product-is-delivered-in-four-stages-with-spikes-beside-them]]),
  and the session's assignment of executing roles.
