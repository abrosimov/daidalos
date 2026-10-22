---
note_id: 20261022211006
created: 2026-10-22
language: en
type: note
subtype: decision
retention: active
aliases:
  - "D-00006"
status: accepted
supersedes: []
superseded_by: []
fpf_patterns: []
---
# D-00006 — Every check declares the outcome it must report, and a mismatch is a deviation

## Decision

Every check declares its outcome. A check that must be violated and is not
is a deviation, never a pass. Nothing is skipped or weakened to pass.

## Consequences

- The outcome vocabulary is closed: holds, or a named property violated; a
  rival, a finding and a witness must be violated.
- The tool's exit status is the comparison of reported with declared
  outcome.
- A counterexample lands before the change that answers it.

## Evidence

The owner's task statement of 2026-10-22, § "What I have decided".
