---
note_id: "20261110130000075"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00043"
covers:
  - "[[REQ-00025-every-artefact-is-verified-by-sha256]]"
  - "[[REQ-00026-results-are-reproducible]]"
exercises:
  - "[[INV-00008-every-external-artefact-matches-its-pinned-sha256]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "rebuild-reads-the-mirror"
authorship: agent
assistant: claude-fable-5-1
---
# SC-00043 — A release rebuilds from the mirror after upstream moved

**Given** a release whose pins name an artefact that upstream has since
replaced under the same name

**When** the release is rebuilt from its tag

**Then** the build reads the artefact from the mirror, verifies it against
its pin and succeeds