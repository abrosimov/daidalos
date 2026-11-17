---
note_id: "20261110130000039"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00007"
covers:
  - "[[REQ-00001-run-a-named-verifier-on-a-mounted-directory]]"
exercises:
  - "[[INV-00007-entrypoint-exit-codes-are-disjoint-from-tool-and-docker-codes]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "unknown-verifier-usage-code"
authorship: agent
assistant: claude-fable-5-1
---
# SC-00007 — An unknown verifier name is refused with the usage code

**Given** the image of [[stage-01-the-wrapper]]

**When** Petra runs it with the first argument `tlcc`

**Then** the container exits with the entrypoint's usage code — a code no
bundled tool, JVM launcher or container runtime uses — and names the valid
verifiers and commands; no tool is started