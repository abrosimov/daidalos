---
note_id: "20261110130000063"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00031"
covers:
  - "[[REQ-00031-check-with-apalache-naming-a-violation-only-when-the-report-identifies-it]]"
exercises:
  - "[[INV-00006-a-violated-property-is-named-only-from-the-tools-report]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "violation-among-two-listed-invariants-is-not-named"
authorship: agent
assistant: claude-fable-5-1
---
# SC-00031 — A violation among two listed invariants is not named

**Given** a holding Apalache check listing `Ranges` and `Filled`, where
`Filled` fails

**When** Mira runs it judged

**Then** the verdict is `fail`, and the record says that a state invariant
of the two listed was violated and names neither