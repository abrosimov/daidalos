---
note_id: "20261110130000079"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00047"
covers:
  - "[[REQ-00033-keep-implicit-tool-output-in-scratch-and-write-as-the-directory-owner]]"
exercises:
  - "[[INV-00011-a-judged-run-writes-only-under-the-scratch-directory]]"
  - "[[INV-00012-files-a-run-creates-belong-to-the-directorys-owner]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "smoke-leaves-a-clean-tree-and-no-root-owned-file"
authorship: agent
assistant: claude-fable-5-1
---
# SC-00047 — The smoke suite leaves a clean tree and no root-owned file

**Given** the template in a model directory owned by a non-root user on a
Linux runner

**When** the smoke suite runs every verifier and the full judged run in it

**Then** `git status` shows changes only under `.build/`, and no file in the
directory is owned by root