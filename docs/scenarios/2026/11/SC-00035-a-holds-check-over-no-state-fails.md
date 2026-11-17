---
note_id: "20261110130000067"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00035"
covers:
  - "[[REQ-00038-keep-every-expected-violations-counterexample-and-compare-it-structurally]]"
exercises:
  - "[[INV-00001-a-check-passes-only-on-its-declared-outcome-and-property]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "holds-check-over-no-state-fails"
authorship: agent
assistant: claude-fable-5-1
---
# SC-00035 — A HOLDS check over no state fails

**Given** a check expecting `HOLDS` whose configuration admits no initial
state

**When** Mira runs it

**Then** the verdict is `fail`, reported as "no state was distinguished",
although TLC's own exit status was 0