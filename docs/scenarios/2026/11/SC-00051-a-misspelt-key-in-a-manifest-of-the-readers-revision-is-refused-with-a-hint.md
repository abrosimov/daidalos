---
note_id: "20261126110000051"
created: 2026-11-26
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00051"
covers:
  - "[[REQ-00039-the-manifest-schema-names-its-revision-and-a-reader-judges-unknown-keys-by-it]]"
  - "[[REQ-00017-validate-a-model-directory]]"
exercises:
  - "[[INV-00003-every-check-declares-exactly-one-expected-outcome]]"
status: proposed
supersedes:
  - "[[SC-00014-a-misspelt-key-in-a-manifest-is-refused]]"
superseded_by: []
anchored_by:
  - "manifest-sample-refuses-a-misspelt-key"
authorship: agent
assistant: claude-opus-5-5
---
# SC-00051 — A misspelt key in a manifest of the reader's revision is refused with a hint

**Given** a `daidalos.jsonc` whose `revision` is the reader's own, one of
whose checks carries the unknown key `expected` instead of `expect`

**When** Mira validates the unit

**Then** validation reports the key as an error with its line and column
and the hint `expect`, and exits with the invalid-manifest code; nothing
runs, and the key is not reported as a mere warning

## Notes

The same key in a manifest whose revision is newer than the reader's is a
warning, not an error; that case is a row of
[[REQ-00039-the-manifest-schema-names-its-revision-and-a-reader-judges-unknown-keys-by-it]],
not this scenario.
