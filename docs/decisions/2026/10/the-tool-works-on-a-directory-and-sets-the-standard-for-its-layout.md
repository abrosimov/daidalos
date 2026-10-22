---
note_id: 20261022211003
created: 2026-10-22
language: en
type: note
subtype: decision
retention: active
aliases:
  - "D-00003"
status: accepted
supersedes: []
superseded_by: []
fpf_patterns: []
---
# D-00003 — The tool works on a directory it is pointed at and sets the standard for its layout and manifest

## Decision

daidalos operates on one directory, given or current, and publishes the
standard for its layout and manifest. Where a practice exists it is adopted
and extended; invention only where none exists.

## Consequences

- No global project state: a directory with a manifest is a project.
- First practices to adopt: `tlaplus/Examples`, TLC's `.cfg` conventions,
  `MC*.tla`; to extend: apme's catalogue and nomos's manifest.
- A repository may hold several directories; nothing above them is
  standardised.

## Evidence

The owner's task statement of 2026-10-22, § "What I have decided".
