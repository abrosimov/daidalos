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

`daidalos doctor` reports: Java present and at least the pinned version;
each pinned tool present with matching sha256 and reported identity (TLC
banner, tla2tools calver, tlapm commit); the TLAPS back ends `tlapm --config`
lists, found or missing; cores, memory against Apalache's 4 GB heap, disk,
a writable temporary directory; for a directory, the manifest validates and
every needed tool is present. Exit 1 only when a given directory cannot be
served. `doctor` writes nothing; `tools fetch` does.

## Rivals

Existence checks only: nomos's 2026-09-03 incident passed a jar of the right
name and wrong bytes through a cache. Fetching as a side effect: the devbox
agent's rule, "a missing tool is reported, not downloaded", keeps `doctor`
read-only.

## Consequences

- `doctor` runs first in every tier, so a wrong Java or a missing back end
  fails before a check runs and is reported as such.
- The report is protobuf JSON.

## Evidence

nomos `setup.sh` lines 42–56 and commit `b8c2d75`; devbox
`formal_model_writer.md`, Pre-Flight Verification; Apalache
`installation/index.md` ("at least 4GB"), `running.md`; tlapm Linux download
page (`tlapm --config`). Fetched 2026-10-22.
