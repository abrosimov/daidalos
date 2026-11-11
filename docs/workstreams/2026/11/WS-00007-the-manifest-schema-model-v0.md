---
note_id: "20261110130000012"
created: 2026-11-10
language: en
type: note
subtype: workstream
retention: active
aliases:
  - "WS-00007"
implements:
  - "[[REQ-00029-the-manifest-schema-is-versioned-and-strict]]"
  - "[[REQ-00017-validate-a-model-directory]]"
  - "[[REQ-00038-keep-every-expected-violations-counterexample-and-compare-it-structurally]]"
verifies:
  - "[[SC-00014-a-misspelt-key-in-a-manifest-is-refused]]"
  - "[[SC-00015-a-manifest-that-declares-a-counterexample-policy-is-refused]]"
  - "[[INV-00003-every-check-declares-exactly-one-expected-outcome]]"
  - "[[INV-00033-every-expected-violation-keeps-its-counterexample-and-no-policy-is-declared]]"
depends_on: []
agent: "api-designer"
status: planned
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# WS-00007 — The manifest schema model.v0

Stage: [[stage-02-the-standard]].

## Outcome

The manifest schema exists as the package `<name>.model.v0`, with the fields
of [[product-specification-model-directory]] as the decisions that followed
it read them: no `counterexamples` field, no module `role`, no `kind` value
`PROPERTY`, options fitting each tool and mode, `project` on a witness
check, and no expected outcome for TLC `COVERAGE`. A manifest names the
package in its header and is laid out by the formatter; a breaking-change
check guards the schema.

## Scope

In:

- the manifest schema and its field comments
- the breaking-change check of
  [[REQ-00029-the-manifest-schema-is-versioned-and-strict]]
- sample manifests used by tests

Out:

- the Go validation ([[WS-00009-validate-the-manifest-and-its-checks]],
  [[WS-00010-validate-the-directory-the-modules-and-the-references]])
- the trace, evidence and journal packages
  ([[WS-00008-the-trace-evidence-and-journal-schemas]]) and the vector
  package ([[WS-00016-converter-conformance-vectors-and-the-vector-schema]])

## Done when

- The generic text-protobuf parser refuses the manifests of
  [[SC-00014-a-misspelt-key-in-a-manifest-is-refused]] and
  [[SC-00015-a-manifest-that-declares-a-counterexample-policy-is-refused]]
  against the schema; both scenarios pass at user level once
  [[WS-00009-validate-the-manifest-and-its-checks]] lands.
- Every committed manifest reads into the schema and is laid out by the
  formatter with no change.
- The tools and modes that may carry `project` are settled and recorded for
  the option tables of
  [[D-038-a-check-carries-exactly-the-options-of-its-tool-and-mode]], as
  [[D-047-one-protobuf-family-carries-traces-evidence-vectors-and-journals]]
  asks.

## Notes for the executor

- Field by field: [[domain-model-bridge]]; modes and admissible outcomes:
  [[domain-model-glossary]].
- Accepted:
  [[D-045-every-schema-package-carries-the-suffix-v0-and-the-image-starts-at-0-1-0]],
  [[D-046-the-trace-of-every-expected-violation-is-kept-in-the-repository-and-written-only-by-the-tool]],
  [[D-047-one-protobuf-family-carries-traces-evidence-vectors-and-journals]],
  [[D-048-a-judged-coverage-check-has-no-exception-list-and-the-configuration-defines-the-scenario]].
  Proposed, and the stage rests on them:
  [[D-017-a-check-names-a-configuration-file-on-disk]],
  [[D-019-held-and-active-are-declared-per-model]],
  [[D-032-model-links-follow-the-repositorys-documentation-form]],
  [[D-033-a-tlc-checks-deadlock-setting-lives-in-its-configuration]],
  [[D-036-an-expected-outcome-is-a-holding-outcome-or-a-violation]],
  [[D-037-a-module-declaration-carries-a-path-and-the-pluscal-flag-only]],
  [[D-038-a-check-carries-exactly-the-options-of-its-tool-and-mode]].
- Outcome vocabulary:
  [[D-028-the-expected-outcome-vocabulary-read-from-exit-code-and-report]]
  (`proposed`); coverage reads with
  [[OQ-005-whether-a-judged-coverage-check-only-reports-or-requires-every-action-reached]],
  which is open (DM-14 of [[domain-model]]).
