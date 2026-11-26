---
note_id: "20261110130000046"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00014"
covers:
  - "[[REQ-00029-the-manifest-schema-is-versioned-and-strict]]"
  - "[[REQ-00017-validate-a-model-directory]]"
exercises:
  - "[[INV-00003-every-check-declares-exactly-one-expected-outcome]]"
status: superseded
supersedes: []
superseded_by:
  - "[[SC-00051-a-misspelt-key-in-a-manifest-of-the-readers-revision-is-refused-with-a-hint]]"
anchored_by:
  - "misspelt-manifest-key-refused"
authorship: agent
assistant: claude-fable-5-1
---
# SC-00014 — A misspelt key in a manifest is refused

**Given** a manifest one of whose checks carries the unknown key `expected`
instead of `expect`

**When** Mira validates the directory

**Then** validation reports the key and its line and exits with the
invalid-manifest code; nothing runs