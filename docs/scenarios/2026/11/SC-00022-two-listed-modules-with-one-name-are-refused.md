---
note_id: "20261110130000054"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00022"
covers:
  - "[[REQ-00036-resolve-modules-across-listed-directories-and-dependencies]]"
exercises:
  - "[[INV-00021-every-module-reference-resolves-to-exactly-one-source]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "two-modules-with-one-name-refused"
authorship: agent
assistant: claude-fable-5-1
---
# SC-00022 — Two listed modules with one name are refused

**Given** `spec/Graph.tla` and `probes/Graph.tla`, both listed in the
manifest

**When** Mira validates the directory

**Then** validation refuses the duplicate module name, naming both paths