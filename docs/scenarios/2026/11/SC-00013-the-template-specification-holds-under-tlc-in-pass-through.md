---
note_id: "20261110130000045"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00013"
covers:
  - "[[REQ-00003-check-with-tlc]]"
  - "[[REQ-00001-run-a-named-verifier-on-a-mounted-directory]]"
exercises: []
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "template-specification-holds-under-tlc"
authorship: agent
assistant: claude-fable-5-1
---
# SC-00013 — The template's specification holds under TLC in pass-through

**Given** the template directory of [[stage-01-the-wrapper]] and its
configuration under which the invariant holds

**When** Petra runs the TLC verifier with that configuration on the
template's module

**Then** TLC reports no error and its state counts, and the container exits
with TLC's success status