---
note_id: "20261110130000059"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00027"
covers:
  - "[[REQ-00017-validate-a-model-directory]]"
  - "[[REQ-00023-ship-a-template-model-directory]]"
exercises:
  - "[[INV-00017-the-manifest-and-the-directory-name-the-same-files]]"
  - "[[INV-00028-the-pluscal-flag-matches-the-module-and-is-checked]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "template-validates-with-no-finding"
authorship: agent
assistant: claude-fable-5-1
---
# SC-00027 — The template validates with no finding

**Given** the template directory with its manifest, unchanged

**When** Mira validates it

**Then** validation reports no finding and exits with success