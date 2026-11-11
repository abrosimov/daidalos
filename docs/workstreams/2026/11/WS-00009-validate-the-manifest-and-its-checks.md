---
note_id: "20261110130000014"
created: 2026-11-10
language: en
type: note
subtype: workstream
retention: active
aliases:
  - "WS-00009"
implements:
  - "[[REQ-00017-validate-a-model-directory]]"
  - "[[REQ-00029-the-manifest-schema-is-versioned-and-strict]]"
  - "[[REQ-00031-check-with-apalache-naming-a-violation-only-when-the-report-identifies-it]]"
  - "[[REQ-00035-report-constructs-no-holding-check-establishes]]"
verifies:
  - "[[SC-00018-an-expected-violation-without-a-property-is-reported]]"
  - "[[SC-00019-an-apalache-contrast-listing-two-invariants-is-refused]]"
  - "[[SC-00020-a-construct-no-holding-check-establishes-is-reported]]"
  - "[[SC-00014-a-misspelt-key-in-a-manifest-is-refused]]"
  - "[[SC-00015-a-manifest-that-declares-a-counterexample-policy-is-refused]]"
  - "[[INV-00003-every-check-declares-exactly-one-expected-outcome]]"
  - "[[INV-00004-an-expected-violation-names-a-property-its-run-checks]]"
  - "[[INV-00005-an-expected-violation-is-identifiable-from-the-tools-report]]"
  - "[[INV-00023-every-declared-construct-is-established-by-a-holding-check]]"
  - "[[INV-00024-check-ids-are-unique-and-stable]]"
  - "[[INV-00025-deadlock-checking-is-off-only-with-a-stated-reason]]"
  - "[[INV-00026-a-check-is-well-formed-for-its-tool-and-mode]]"
  - "[[INV-00027-symmetry-is-not-combined-with-a-liveness-property]]"
  - "[[INV-00028-the-pluscal-flag-matches-the-module-and-is-checked]]"
  - "[[INV-00033-every-expected-violation-keeps-its-counterexample-and-no-policy-is-declared]]"
depends_on:
  - "[[WS-00007-the-manifest-schema-model-v0]]"
  - "[[WS-00004-process-supervision-file-ownership-and-exit-codes]]"
agent: "software-engineer-go"
status: planned
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# WS-00009 — Validate the manifest and its checks

Stage: [[stage-02-the-standard]].

## Outcome

`validate` reads `manifest.txtpb` through the generated types, refuses an
unknown key or a wrong type, and applies every checked rule about the
manifest's own content and its checks' configurations — expected outcomes,
violated properties and their identifiability, kinds, deadlock reasons,
symmetry with liveness, the PlusCal flag and translation checks, option
fields per tool and mode, unique ids, constructs — reporting every finding
of one run with the rule's id, the file and the field.

## Scope

In:

- validation of the manifest, its checks and the configurations they name
- the report of findings and the invalid-manifest exit

Out:

- the directory listing, module parsing and resolution, references and
  orphan files
  ([[WS-00010-validate-the-directory-the-modules-and-the-references]])
- any run of a check ([[stage-03-the-judge]])

## Done when

- [[SC-00018-an-expected-violation-without-a-property-is-reported]],
  [[SC-00019-an-apalache-contrast-listing-two-invariants-is-refused]],
  [[SC-00020-a-construct-no-holding-check-establishes-is-reported]],
  [[SC-00014-a-misspelt-key-in-a-manifest-is-refused]] and
  [[SC-00015-a-manifest-that-declares-a-counterexample-policy-is-refused]]
  pass.
- Three findings in one directory are reported in one run (row 6 of
  [[REQ-00017-validate-a-model-directory]]).
- Each invariant this stream verifies has a test carrying a `tests` code
  anchor on its `#Statement`.

## Notes for the executor

- Rules: [[product-specification-model-rules]] and
  [[product-specification-counterexample-rules]]; row 5 of
  [[REQ-00017-validate-a-model-directory]] (rule R23 as a policy) is void
  under
  [[D-046-the-trace-of-every-expected-violation-is-kept-in-the-repository-and-written-only-by-the-tool]].
- Aggregate Model and its commands: [[domain-model-model-definition]].
- Proposed decisions the rules rest on:
  [[D-019-held-and-active-are-declared-per-model]],
  [[D-033-a-tlc-checks-deadlock-setting-lives-in-its-configuration]],
  [[D-036-an-expected-outcome-is-a-holding-outcome-or-a-violation]],
  [[D-038-a-check-carries-exactly-the-options-of-its-tool-and-mode]].
