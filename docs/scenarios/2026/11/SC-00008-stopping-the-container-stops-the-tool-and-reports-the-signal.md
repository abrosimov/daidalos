---
note_id: "20261110130000040"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00008"
covers:
  - "[[REQ-00032-pass-tool-outcomes-through-under-documented-defaults]]"
exercises:
  - "[[INV-00007-entrypoint-exit-codes-are-disjoint-from-tool-and-docker-codes]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "docker-stop-exits-143"
authorship: agent
assistant: claude-fable-5-1
---
# SC-00008 — Stopping the container stops the tool and reports the signal

**Given** a TLC run in progress in the container

**When** Petra stops it with `docker stop`

**Then** the container exits with 143 and no TLC process remains