---
note_id: "20261110130000037"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: buried
aliases:
  - "SC-00005"
covers:
  - "[[REQ-00032-pass-tool-outcomes-through-under-documented-defaults]]"
  - "[[REQ-00002-parse-with-sany]]"
exercises:
  - "[[INV-00031-pass-through-adds-exactly-the-documented-defaults-the-caller-did-not-give]]"
status: superseded
supersedes: []
superseded_by:
  - "[[SC-00050-a-sany-parse-error-exits-with-sanys-own-non-zero-status-in-pass-through]]"
anchored_by:
  - "sany-parse-error-exits-non-zero"
authorship: agent
assistant: claude-fable-5-1
---
# SC-00005 — A SANY parse error exits non-zero in pass-through

**Given** a module with a syntax error on line 12

**When** Petra runs the SANY verifier on it pass-through, with no flags

**Then** SANY's error naming line 12 is shown unaltered and the container
exits with 2, SANY's syntax-failure status; it does not exit 0