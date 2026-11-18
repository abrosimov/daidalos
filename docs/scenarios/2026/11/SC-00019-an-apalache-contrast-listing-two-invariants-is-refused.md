---
note_id: "20261110130000051"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00019"
covers:
  - "[[REQ-00031-check-with-apalache-naming-a-violation-only-when-the-report-identifies-it]]"
exercises:
  - "[[INV-00005-an-expected-violation-is-identifiable-from-the-tools-report]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "apalache-contrast-two-invariants-refused"
authorship: agent
assistant: claude-fable-5-1
---
# SC-00019 — An Apalache contrast listing two invariants is refused

**Given** an Apalache contrast expecting `Filled` violated that lists the
invariants `Ranges` and `Filled`

**When** Mira validates the directory

**Then** validation refuses the check, naming rule R7 and the two invariants