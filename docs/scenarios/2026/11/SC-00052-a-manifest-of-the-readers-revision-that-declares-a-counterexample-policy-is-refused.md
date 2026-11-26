---
note_id: "20261126110000052"
created: 2026-11-26
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00052"
covers:
  - "[[REQ-00038-keep-every-expected-violations-counterexample-and-compare-it-structurally]]"
  - "[[REQ-00039-the-manifest-schema-names-its-revision-and-a-reader-judges-unknown-keys-by-it]]"
exercises:
  - "[[INV-00033-every-expected-violation-keeps-its-counterexample-and-no-policy-is-declared]]"
status: proposed
supersedes:
  - "[[SC-00015-a-manifest-that-declares-a-counterexample-policy-is-refused]]"
superseded_by: []
anchored_by: []
authorship: agent
assistant: claude-opus-5-5
---
# SC-00052 — A manifest of the reader's revision that declares a counterexample policy is refused

**Given** a `daidalos.jsonc` whose `revision` is the reader's own,
carrying a `counterexamples` key

**When** Mira validates the unit

**Then** validation reports `counterexamples` as an error, a key that
`daidalos.model.v0` at that revision does not declare, with its line and
column, and exits with the invalid-manifest code; no judged run starts
