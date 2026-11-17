---
note_id: "20261110130000055"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00023"
covers:
  - "[[REQ-00022-report-held-and-active-status]]"
exercises:
  - "[[INV-00015-a-held-model-carries-no-evidences-anchor-and-reports-as-held]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "held-model-evidences-anchor-reported"
authorship: agent
assistant: claude-fable-5-1
---
# SC-00023 — A held model with an evidences anchor is reported

**Given** a held model whose manifest carries an `evidences` anchor above a
check

**When** Mira validates the directory

**Then** validation reports rule R31 for that anchor