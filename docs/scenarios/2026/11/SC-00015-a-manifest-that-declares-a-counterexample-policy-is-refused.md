---
note_id: "20261110130000047"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00015"
covers:
  - "[[REQ-00038-keep-every-expected-violations-counterexample-and-compare-it-structurally]]"
  - "[[REQ-00029-the-manifest-schema-is-versioned-and-strict]]"
exercises:
  - "[[INV-00033-every-expected-violation-keeps-its-counterexample-and-no-policy-is-declared]]"
status: superseded
supersedes: []
superseded_by:
  - "[[SC-00052-a-manifest-of-the-readers-revision-that-declares-a-counterexample-policy-is-refused]]"
anchored_by:
  - "counterexample-policy-field-refused"
authorship: agent
assistant: claude-fable-5-1
---
# SC-00015 — A manifest that declares a counterexample policy is refused

**Given** a manifest carrying a `counterexamples` field

**When** Mira validates the directory

**Then** validation refuses the field as one `<name>.model.v0` does not
declare, and exits with the invalid-manifest code