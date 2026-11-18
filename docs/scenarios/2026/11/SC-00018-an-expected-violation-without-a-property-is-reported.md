---
note_id: "20261110130000050"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00018"
covers:
  - "[[REQ-00017-validate-a-model-directory]]"
exercises:
  - "[[INV-00004-an-expected-violation-names-a-property-its-run-checks]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "expected-violation-without-property-reported"
authorship: agent
assistant: claude-fable-5-1
---
# SC-00018 — An expected violation without a property is reported

**Given** a check `counter.mutex.no-lock` that expects an invariant
violation and has no `violates`

**When** Mira validates the directory

**Then** validation reports rule R7 for that check