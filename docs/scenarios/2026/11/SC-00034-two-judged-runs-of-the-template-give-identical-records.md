---
note_id: "20261110130000066"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00034"
covers:
  - "[[REQ-00020-write-the-record-of-a-run]]"
  - "[[REQ-00026-results-are-reproducible]]"
exercises:
  - "[[INV-00018-two-judged-runs-give-byte-identical-records]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "two-judged-runs-of-the-template-give-identical-records"
authorship: agent
assistant: claude-fable-5-1
---
# SC-00034 — Two judged runs of the template give identical records

**Given** the template directory

**When** Otto runs every check twice with the same image

**Then** the two run records are identical byte for byte