---
note_id: "20261110130000023"
created: 2026-11-10
language: en
type: note
subtype: workstream
retention: active
aliases:
  - "WS-00018"
implements:
  - "[[REQ-00019-run-declared-checks-and-judge-their-outcomes]]"
  - "[[REQ-00020-write-the-record-of-a-run]]"
  - "[[REQ-00022-report-held-and-active-status]]"
  - "[[REQ-00035-report-constructs-no-holding-check-establishes]]"
  - "[[REQ-00004-simulate-with-tlc]]"
  - "[[REQ-00006-dump-the-state-graph-as-dot]]"
  - "[[REQ-00011-test-an-action-with-apalache]]"
  - "[[REQ-00012-check-proofs-with-tlaps]]"
  - "[[REQ-00016-set-jvm-options-per-run]]"
  - "[[REQ-00031-check-with-apalache-naming-a-violation-only-when-the-report-identifies-it]]"
  - "[[REQ-00037-translate-pluscal-without-touching-other-files-and-detect-stale-translations]]"
  - "[[REQ-00038-keep-every-expected-violations-counterexample-and-compare-it-structurally]]"
verifies:
  - "[[SC-00033-a-contrast-whose-violation-disappears-fails]]"
  - "[[SC-00034-two-judged-runs-of-the-template-give-identical-records]]"
  - "[[SC-00035-a-holds-check-over-no-state-fails]]"
  - "[[SC-00031-a-violation-among-two-listed-invariants-is-not-named]]"
  - "[[SC-00032-an-unproved-step-fails-the-judged-proof-check]]"
  - "[[INV-00001-a-check-passes-only-on-its-declared-outcome-and-property]]"
  - "[[INV-00002-a-judged-run-passes-only-when-every-selected-check-passes]]"
  - "[[INV-00011-a-judged-run-writes-only-under-the-scratch-directory]]"
  - "[[INV-00016-held-checks-run-and-are-judged-as-active-ones]]"
  - "[[INV-00018-two-judged-runs-give-byte-identical-records]]"
  - "[[INV-00020-no-run-reads-outside-the-mount-and-the-image]]"
depends_on:
  - "[[WS-00010-validate-the-directory-the-modules-and-the-references]]"
  - "[[WS-00011-list-the-checks-and-copy-the-template]]"
  - "[[WS-00017-outcome-readers-and-trace-converters]]"
  - "[[WS-00021-spike-state-counts-under-several-tlc-workers]]"
agent: "software-engineer-go"
status: planned
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# WS-00018 — The check command and the run record

Stage: [[stage-03-the-judge]].

## Outcome

`check <patterns>` validates first and refuses to start on any finding,
copies the sources once into scratch, runs each selected check with its
declared tool, mode and options, judges it against its declared outcome —
the zero-state rule included — labels a held model's results as held, writes
the `RunRecord` as protobuf JSON ordered by id with no times, and fails when
any selected check is not `pass` or when the patterns select none.

## Scope

In:

- the `check` command, its snapshot and its per-check runs (workers,
  fingerprint, heap, timeout, graph output, translation comparison,
  `--strict` proofs)
- judging and the run record

Out:

- kept-counterexample comparison and writing
  ([[WS-00019-kept-counterexamples]])
- vectors ([[WS-00020-vectors-from-witness-checks]])
- a judged coverage check
  ([[OQ-005-whether-a-judged-coverage-check-only-reports-or-requires-every-action-reached]],
  [[D-048-a-judged-coverage-check-has-no-exception-list-and-the-configuration-defines-the-scenario]])

## Done when

- [[SC-00033-a-contrast-whose-violation-disappears-fails]],
  [[SC-00034-two-judged-runs-of-the-template-give-identical-records]] and
  [[SC-00035-a-holds-check-over-no-state-fails]] pass, and so do the
  scenarios of [[WS-00017-outcome-readers-and-trace-converters]].
- The template's holding checks pass; its expected violations are judged by
  outcome, and comparison with kept files arrives with
  [[WS-00019-kept-counterexamples]].

## Notes for the executor

- Proposed decisions the stream rests on:
  [[D-028-the-expected-outcome-vocabulary-read-from-exit-code-and-report]],
  [[D-038-a-check-carries-exactly-the-options-of-its-tool-and-mode]] (one
  worker for violations and simulations),
  [[D-040-a-judged-run-starts-only-on-a-valid-model-and-runs-on-a-snapshot]]
  (valid model first, snapshot),
  [[D-019-held-and-active-are-declared-per-model]].
- Zero-state rule R32: [[product-specification-counterexample-rules]]; state
  machines: [[domain-model-judging]] read with
  [[domain-model-kept-counterexample]].
- The record's fields for multi-worker checks follow the result of
  [[WS-00021-spike-state-counts-under-several-tlc-workers]].
