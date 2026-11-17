---
note_id: "20261110130000042"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00010"
covers:
  - "[[REQ-00013-report-the-tools-inside]]"
exercises:
  - "[[INV-00008-every-external-artefact-matches-its-pinned-sha256]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "tools-report-lists-every-pin"
authorship: agent
assistant: claude-fable-5-1
---
# SC-00010 — The tools report lists every pinned tool with its digest

**Given** the image of [[stage-01-the-wrapper]] on `linux/amd64`

**When** Otto asks it for its tools

**Then** each of tla2tools, Apalache, tlapm with its back ends, Community
Modules and the JDK is listed with its version, its sha256 and its banner,
and the image's version and platform are named