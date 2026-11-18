---
note_id: "20261110130000077"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00045"
covers:
  - "[[REQ-00024-two-platforms-with-identical-tools]]"
exercises:
  - "[[INV-00010-both-platforms-carry-the-same-tool-and-back-end-versions]]"
  - "[[INV-00018-two-judged-runs-give-byte-identical-records]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "smoke-template-records-differ-only-in-the-platform"
authorship: agent
assistant: claude-fable-5-1
---
# SC-00045 — The template's records of both platforms differ only in the platform

**Given** the template directory

**When** the release pipeline runs its full judged run on each platform's
image

**Then** the two run records are identical except for the platform field;
any other difference blocks the release