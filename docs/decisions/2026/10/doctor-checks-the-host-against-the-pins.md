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
fpf_patterns:
  - "SYSE.30"
---
# D-00013 — doctor checks the host against the pins and the directory's needs

## Decision

`daidalos doctor` reports, and exits 1 only when a directory given to it
cannot be served: Java present and at least the version the pins require;
each pinned tool present with a matching sha256 and a matching reported
identity (TLC's banner, a rolling tla2tools build's calver, tlapm's
commit); the TLAPS back ends `tlapm --config` lists, each found or
missing; cores, memory against Apalache's 4 GB default heap, free disk for
the cache and a writable temporary directory; and, for a directory, that
its manifest validates and every tool its checks need is present. A run
inside the image passes `doctor` by construction, and a host that passes
it reproduces what the image reports.

## Why this and not the rivals

- Checking only that the tools exist: nomos's 2026-09-03 incident shows a
  tool of the right name and the wrong bytes passing a cache; the digest
  and the identity are the check.
- Fetching what is missing as a side effect: the devbox agent's rule, "a
  missing tool is reported, not downloaded", keeps `doctor` read-only;
  `tools fetch` is the command that writes.

## Consequences

- `doctor` is the first command of every tier in CI, so a wrong Java or a
  missing back end fails before a check runs and is reported as such, not
  as a check failure.
- The report is protobuf JSON like every program-written file, so CI can
  keep it with the run records.

## Evidence

- nomos `tla/scripts/setup.sh` lines 42–56 (`verify_build` against
  `TLCGet("revision").calver`) and commit `b8c2d75` at `73ce4f8`.
- devbox-setup `roles/devbox/files/dot_ai/agents/formal_model_writer.md`,
  Pre-Flight Verification.
- `apalache-mc/apalache` `docs/src/apalache/installation/index.md` ("at
  least 4GB") and `running.md` (`JVM_ARGS`, default heap `4096m`), fetched
  2026-10-22.
- `tlaplus/tlapm` `doc/web/content/Download/Binaries/Linux.html` (`tlapm
  --config` lists bundled backends), fetched 2026-10-22.
