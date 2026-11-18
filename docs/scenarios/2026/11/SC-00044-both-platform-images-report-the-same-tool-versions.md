---
note_id: "20261110130000076"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00044"
covers:
  - "[[REQ-00024-two-platforms-with-identical-tools]]"
  - "[[REQ-00013-report-the-tools-inside]]"
exercises:
  - "[[INV-00010-both-platforms-carry-the-same-tool-and-back-end-versions]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "both-platforms-report-the-same-versions"
authorship: agent
assistant: claude-fable-5-1
---
# SC-00044 — Both platform images report the same tool versions

**Given** the `linux/amd64` and `linux/arm64` images of one version

**When** Otto asks each for its tools

**Then** both list the same version of every tool, library and back end; an
artefact built on arm64 shows its own sha256