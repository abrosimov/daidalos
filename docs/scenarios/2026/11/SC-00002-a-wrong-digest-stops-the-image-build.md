---
note_id: "20261110130000034"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00002"
covers:
  - "[[REQ-00025-every-artefact-is-verified-by-sha256]]"
exercises:
  - "[[INV-00008-every-external-artefact-matches-its-pinned-sha256]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "wrong-digest-stops-the-build"
authorship: agent
assistant: claude-fable-5-1
---
# SC-00002 — A wrong digest stops the image build

**Given** a copy of the pins file in which the sha256 of one artefact has
been deliberately altered

**When** the image is built from that copy

**Then** the build fails before any image is produced and names the artefact
whose bytes do not match its pin