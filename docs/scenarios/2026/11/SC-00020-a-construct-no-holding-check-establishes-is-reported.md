---
note_id: "20261110130000052"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00020"
covers:
  - "[[REQ-00035-report-constructs-no-holding-check-establishes]]"
exercises:
  - "[[INV-00023-every-declared-construct-is-established-by-a-holding-check]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "construct-without-holding-check-reported"
authorship: agent
assistant: claude-fable-5-1
---
# SC-00020 — A construct no holding check establishes is reported

**Given** a manifest whose construct `mutual-exclusion` is named only by a
contrast

**When** Mira validates the directory

**Then** the construct is reported as established by no holding check