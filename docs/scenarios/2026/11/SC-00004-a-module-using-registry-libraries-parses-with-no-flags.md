---
note_id: "20261110130000036"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00004"
covers:
  - "[[REQ-00002-parse-with-sany]]"
exercises:
  - "[[INV-00031-pass-through-adds-exactly-the-documented-defaults-the-caller-did-not-give]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "registry-libraries-parse-with-no-flags"
authorship: agent
assistant: claude-fable-5-1
---
# SC-00004 — A module using registry libraries parses with no flags

**Given** a module that `EXTENDS Naturals, SequencesExt, Apalache`

**When** Mira runs the SANY verifier on it with no flag of her own

**Then** it parses with no error, because the registry's directories are on
SANY's library path; she named no path