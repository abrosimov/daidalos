---
note_id: "20261110130000043"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00011"
covers:
  - "[[REQ-00013-report-the-tools-inside]]"
  - "[[REQ-00032-pass-tool-outcomes-through-under-documented-defaults]]"
exercises:
  - "[[INV-00031-pass-through-adds-exactly-the-documented-defaults-the-caller-did-not-give]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "tools-report-json-lists-the-defaults"
authorship: agent
assistant: claude-fable-5-1
---
# SC-00011 — The tools report as protobuf JSON lists the injected defaults

**Given** the image of [[stage-01-the-wrapper]]

**When** Otto asks it for its tools with the machine-readable flag

**Then** the same content comes as protobuf JSON, and it lists, per
verifier, every default a pass-through run adds — exactly the table of
[[D-029-pass-through-adds-a-fixed-documented-set-of-defaults]]