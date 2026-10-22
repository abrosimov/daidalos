---
note_id: 20261022211011
created: 2026-10-22
language: en
type: note
subtype: decision
retention: active
aliases:
  - "D-00011"
status: proposed
supersedes: []
superseded_by: []
fpf_patterns:  - "C.11"
---
# D-00011 — One Apalache run per induction step, and a reused JVM only when measured faster

## Decision

An induction-step check is one Apalache run with every conjunct in `--inv`.
On a violation the conjuncts rerun one by one in manifest order until the
first violation, which the record names. JVM reuse is a per-directory
setting: `per-check` by default, `server` as an option driving Apalache's
gRPC server. `server` becomes the default only by a successor decision that
cites the measured minutes and 179 agreements on apme's gate.

## Rivals

- One run per conjunct (today): names the conjunct at once, at 17 JVM starts
  and 17 encodings of `IndInit` per step.
- Reading Apalache's conjunct numbering from its output: cheaper than a
  second pass, tied to an undocumented numbering.
- Server mode now: its gRPC package still takes breaking changes and its
  JSON-RPC server is work in progress.

Protected: the violated conjunct is named on every failure, outcomes equal
the per-conjunct runs. Measured: the gate's minutes on two cores. Given up:
a second pass on failure.

## Consequences

- `apalache.inv` is a list on an induction-step check; the record keeps both
  passes on failure.
- [[gate-and-performance-stage]] measures `per-check` against `server`.

## Evidence

apme PC-00011 measurement note (17 runs, 7,400 s, "the runner splits the
invariant into conjuncts because it cannot tell apart the violations of
several `--inv` arguments"); Apalache `shai/` README and
`json-rpc/README.md`, fetched 2026-10-22.
