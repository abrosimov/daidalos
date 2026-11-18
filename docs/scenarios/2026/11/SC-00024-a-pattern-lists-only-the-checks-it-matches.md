---
note_id: "20261110130000056"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00024"
covers:
  - "[[REQ-00018-list-the-declared-checks]]"
exercises: []
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "pattern-lists-only-the-checks-it-matches"
authorship: agent
assistant: claude-fable-5-1
---
# SC-00024 — A pattern lists only the checks it matches

**Given** a manifest whose checks include `counter.mutex` and
`counter.mutex.no-lock` and others

**When** Otto lists the checks with the pattern `counter.mutex*`

**Then** only the two checks whose ids start with `counter.mutex` are
listed, each with its id, tool, mode, expected outcome and claim