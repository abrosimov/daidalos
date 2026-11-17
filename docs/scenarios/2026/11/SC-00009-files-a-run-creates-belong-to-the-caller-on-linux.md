---
note_id: "20261110130000041"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00009"
covers:
  - "[[REQ-00033-keep-implicit-tool-output-in-scratch-and-write-as-the-directory-owner]]"
exercises:
  - "[[INV-00012-files-a-run-creates-belong-to-the-directorys-owner]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "files-belong-to-the-caller"
authorship: agent
assistant: claude-fable-5-1
---
# SC-00009 — Files a run creates belong to the caller on Linux

**Given** Mira's model directory on a Linux host, owned by her

**When** she runs the image without `--user` and calls every verifier once

**Then** every new file is owned by her uid, and none by root