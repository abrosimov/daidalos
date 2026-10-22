---
note_id: 20261022211013
created: 2026-10-22
language: en
type: note
subtype: decision
retention: active
aliases:
  - "D-00013"
status: proposed
supersedes: []
superseded_by: []
fpf_patterns:  - "SYSE.30"
---
# D-00013 — doctor checks the host against the pins and the directory's needs

## Decision

`daidalos doctor` reports: Java at least the pinned version; each pinned
tool present with matching sha256 and reported identity; the TLAPS back
ends, found or missing; cores, memory, disk, a writable temporary directory;
for a directory, the manifest validates and every needed tool is present.
Exit 1 only when a given directory cannot be served. `doctor` writes
nothing; `tools fetch` does.

## Rivals

Existence checks only: a jar of the right name and the wrong bytes passes a
cache. Fetching as a side effect: keeps `doctor` from being safe to run
anywhere.

## Consequences

`doctor` runs first in every tier, so a wrong Java or a missing back end is
reported as such, not as a check failure. The report is protobuf JSON.

## Evidence

The owner's task statement of 2026-10-22, § "Distribution": "a `doctor`
command that checks the host".
