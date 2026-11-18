---
note_id: "20261110130000081"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00049"
covers:
  - "[[REQ-00026-results-are-reproducible]]"
exercises:
  - "[[INV-00009-a-version-tag-names-one-image-digest]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "release-notes-record-the-index-digest"
  - "release-tag-names-the-recorded-digest"
authorship: agent
assistant: claude-fable-5-1
---
# SC-00049 — The tag 0.1.0 names the digest its release notes record

**Given** the release notes of `0.1.0`, recording its multi-platform digest

**When** the registry is asked for the digest of the tag `0.1.0`

**Then** it is the recorded digest