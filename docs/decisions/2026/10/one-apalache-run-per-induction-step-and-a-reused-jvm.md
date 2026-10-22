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
# D-00011 — One Apalache run per induction step, and a reused JVM only when measured faster

## Decision

A check in mode `induction step` is one Apalache run with every conjunct
of the invariant in `--inv`. On a violation the tool reruns the conjuncts
one by one in manifest order until the first violation and records that
conjunct as the violated property; on success nothing more runs. The
reuse of a JVM across checks is a per-directory setting, `per-check` by
default and `server` as an option that drives Apalache's gRPC server; the
default changes to `server` only by a successor decision that cites the
measured minutes and the 179 agreements on apme's gate.

## Why this and not the rivals

- One run per conjunct, as `tlam` does today: names the violated conjunct
  without a second pass, at seventeen JVM starts and seventeen encodings
  of `IndInit` for one step; the cost apme measured.
- Apalache's own conjunct numbering: reads the flattened conjunct index
  out of the output; cheaper than a second pass but tied to an undocumented
  numbering that a release may change.
- Server mode as the default now: the README of the gRPC server says its
  package still takes breaking changes and the JSON-RPC server is marked
  work in progress; adopting either as the default before measuring would
  trade a measured cost for an unmeasured risk.

What is protected: the violated conjunct is named on every failure, and
the outcomes equal those of the per-conjunct runs. What is measured: the
full gate's minutes on two cores. What is given up: on failure, a second
pass that costs what a failure costs today.

## Consequences

- The manifest's `apalache.inv` is a list on an induction-step check;
  `violates` on a check that must be violated names one conjunct, which the
  second pass confirms.
- The run record keeps both passes on failure.
- [[gate-and-performance-stage]] measures `per-check` against `server`
  and writes the successor decision if `server` wins.

## Evidence

- apme `docs/problem-cards/PC-00011/the-gate-takes-eighty-minutes-and-ci-runs-it-twice-per-commit.md`
  at `32563c1`: 17 runs, 7,400 s, "the runner splits the invariant into
  conjuncts because it cannot tell apart the violations of several `--inv`
  arguments".
- `apalache-mc/apalache` `shai/` README and `json-rpc/README.md`, fetched
  2026-10-22.
