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
fpf_patterns:
  - "C.11"
---
# D-00011 — One check is one run, and an induction step is one Apalache run

## Decision

A check in the manifest is one invocation of its tool. An induction-step
check lists every conjunct of its invariant and runs Apalache once with all
of them in `--inv`; on a violation the conjuncts rerun one by one in
manifest order until the first violation, which the record names.

## Rivals

One run per conjunct: names the conjunct at once, at one JVM start and one
encoding of the induction state per conjunct. Reading Apalache's conjunct
numbering from its output: tied to an undocumented numbering.

Protected: the violated conjunct is named on every failure, and outcomes
equal the per-conjunct runs. Given up: a second pass on failure.

## Consequences

`apalache.inv` is a list; the record keeps both passes on failure. Whether
a long-lived Apalache process is worth adding is a measured candidate of
[[full-gate-stage]], not part of this decision ([[cost-and-measurement]]).

## Evidence

The first adopter's measurement: 17 induction-step runs took 79 % of a
9,400-second gate because its runner split the invariant per conjunct.
