---
note_id: "20261110130000044"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00012"
covers:
  - "[[REQ-00003-check-with-tlc]]"
  - "[[REQ-00032-pass-tool-outcomes-through-under-documented-defaults]]"
exercises:
  - "[[INV-00031-pass-through-adds-exactly-the-documented-defaults-the-caller-did-not-give]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "tlc-finds-the-template-contrast-violation"
authorship: agent
assistant: claude-fable-5-1
---
# SC-00012 — TLC finds the template's contrast violation in pass-through

**Given** the template directory of [[stage-01-the-wrapper]] and its
configuration under which `MutualExclusion` fails

**When** Mira runs the TLC verifier with that configuration on the
template's module

**Then** TLC prints the counterexample naming `MutualExclusion`, the
container exits with 12, and no `states/` directory or `*_TTrace_*` file
appears outside `.build/`