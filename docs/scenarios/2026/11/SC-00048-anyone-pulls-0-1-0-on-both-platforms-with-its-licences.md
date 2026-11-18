---
note_id: "20261110130000080"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00048"
covers:
  - "[[REQ-00028-anyone-can-pull-it]]"
exercises: []
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "anonymous-pull-on-both-platforms-with-licences"
authorship: agent
assistant: claude-fable-5-1
---
# SC-00048 — Anyone pulls 0.1.0 on both platforms, with its licences

**Given** the published version tag `0.1.0`

**When** it is pulled without credentials on `linux/amd64` and on
`linux/arm64`

**Then** both pulls succeed, and the image's licence directory holds the
licence of every bundled tool and of this repository