---
note_id: "20261110130000065"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00033"
covers:
  - "[[REQ-00019-run-declared-checks-and-judge-their-outcomes]]"
exercises:
  - "[[INV-00001-a-check-passes-only-on-its-declared-outcome-and-property]]"
  - "[[INV-00002-a-judged-run-passes-only-when-every-selected-check-passes]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "contrast-whose-violation-disappears-fails"
authorship: agent
assistant: claude-fable-5-1
---
# SC-00033 — A contrast whose violation disappears fails

**Given** the contrast `counter.mutex.no-lock` expecting `MutualExclusion`
violated, after a change that makes the lock unconditional

**When** Mira runs it

**Then** the verdict is `fail`, reported as "expected a violation of
MutualExclusion; none occurred", and the command exits with the entrypoint's
check-failed code