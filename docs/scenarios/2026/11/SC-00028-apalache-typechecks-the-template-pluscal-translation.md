---
note_id: "20261110130000060"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00028"
covers:
  - "[[REQ-00008-typecheck-with-apalache]]"
  - "[[REQ-00023-ship-a-template-model-directory]]"
exercises:
  - "[[INV-00019-a-committed-pluscal-translation-regenerates-unchanged]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by: []
authorship: agent
assistant: claude-fable-5-1
---
# SC-00028 — Apalache typechecks the template's PlusCal translation

**Given** the template's PlusCal module with the type annotations Apalache
needs, retranslated with the pinned translator

**When** Mira runs Apalache `typecheck` on it

**Then** Apalache reports that the module typechecks and exits with success,
and the retranslated module still carries the annotations

## Notes

If this fails, the failure is the spike's result: the template's Apalache
checks then use a separate entry module (risk R5 of [[domain-analysis]]).