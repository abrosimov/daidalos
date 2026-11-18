---
note_id: "20261110130000078"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00046"
covers:
  - "[[REQ-00034-the-template-checks-in-two-minutes-on-two-cpus]]"
exercises: []
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "smoke-template-checks-within-the-budget"
authorship: agent
assistant: claude-fable-5-1
---
# SC-00046 — The template checks in two minutes on two CPUs

**Given** each platform's image already pulled on `ubuntu-latest` and on
`ubuntu-24.04-arm`

**When** the release pipeline runs validation and every template check, the
TLAPS proof included, with `docker run --cpus 2`

**Then** the wall time is at most 120 seconds on each platform and is
recorded with the release; above it, the pipeline fails