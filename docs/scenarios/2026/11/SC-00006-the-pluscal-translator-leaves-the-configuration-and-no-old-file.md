---
note_id: "20261110130000038"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00006"
covers:
  - "[[REQ-00037-translate-pluscal-without-touching-other-files-and-detect-stale-translations]]"
exercises:
  - "[[INV-00031-pass-through-adds-exactly-the-documented-defaults-the-caller-did-not-give]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "pluscal-leaves-the-configuration"
authorship: agent
assistant: claude-fable-5-1
---
# SC-00006 — The PlusCal translator leaves the configuration alone and no .old file behind

**Given** a stale `Counter.tla` with `Counter.cfg` beside it

**When** Mira runs the PlusCal verifier on `Counter.tla` pass-through

**Then** the module is retranslated, `Counter.cfg` is unchanged and no
`Counter.old` appears