---
note_id: "20261110130000053"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00021"
covers:
  - "[[REQ-00017-validate-a-model-directory]]"
exercises:
  - "[[INV-00017-the-manifest-and-the-directory-name-the-same-files]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "undeclared-configuration-reported"
authorship: agent
assistant: claude-fable-5-1
---
# SC-00021 — An undeclared configuration is reported

**Given** `Counter_extra.cfg` on disk, named by no check

**When** Mira validates the directory

**Then** validation reports rule R3 for that file