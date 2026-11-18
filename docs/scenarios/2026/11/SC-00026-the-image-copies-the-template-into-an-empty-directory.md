---
note_id: "20261110130000058"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00026"
covers:
  - "[[REQ-00023-ship-a-template-model-directory]]"
exercises:
  - "[[INV-00012-files-a-run-creates-belong-to-the-directorys-owner]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "image-copies-the-template-into-an-empty-directory"
authorship: agent
assistant: claude-fable-5-1
---
# SC-00026 — The image copies the template into an empty directory

**Given** an empty directory of Petra's

**When** Petra asks the image for the template

**Then** the template's files appear in her directory, owned by her

## Notes

A target that already holds a file the template would write is refused
(DM-13 of [[domain-model]]); that case is a test of
[[WS-00011-list-the-checks-and-copy-the-template]], not this scenario.