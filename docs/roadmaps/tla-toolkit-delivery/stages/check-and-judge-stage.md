---
note_id: 20261022216103
created: 2026-10-22
language: en
type: note
subtype: roadmap-item
retention: active
status: planned
priority: high
roadmap: "[[plan]]"
stage_order: 3
depends_on:  - "[[cheap-tier-stage]]"
fpf_patterns:
  - "C.22.2"
  - "C.11"
---
# Stage 03 — Checks judged against their declared outcomes

## Objective

At the end of this stage daidalos runs TLC and Apalache checks, judges
every outcome against the declared one, writes run records in protobuf
JSON, keeps or derives counterexamples under the directory's policy, and
exits with a status that fails a tier on any deviation. nomos's gate
reports the same eighteen outcomes through daidalos.

## Scope

In:

- TLC and Apalache `check` adapters with apme's reproducibility discipline
  (`-fp 7`, one worker for kept kinds, snapshot of the modules, private
  temporary directory) and nomos's exact-message confirmation
- the judge: declared against observed, the violated property named,
  deviation on a `holds`-shaped run of a check that must be violated
- run records; the canonical trace; the keep policies `full`, `digest`,
  `none`; `trace`; the single writer of packages
- `tier full` and `check <patterns>`

Out:

- batching of induction steps, JVM reuse, profiling
- TLAPS

## Deliverable

The two checkers behind one interface; the judge; the records; the
counterexample commands; nomos's gate reproduced.

## Inputs from the concept

[[the-command-set]]; [[counterexamples]];
[[every-check-declares-the-outcome-it-must-report]];
[[a-check-that-passes-for-the-wrong-reason]].

## Ordering

Waits on the cheap tier. The performance and distribution stages wait on
it.

## How the result is checked

- The migration comparison for nomos shows eighteen agreements and the
  translation row.
- apme's 157 TLC checks agree with `results.json` at a named commit on
  outcome, violated property, state counts and depth; the 22 Apalache
  checks agree on outcome and violated property, one run per conjunct as
  today.
- The deviation fixtures: a witness that holds, a violation of the wrong
  property, a timeout, a tool error; each judged as the concept says.

## What it risks

- apme's byte-for-byte package comparison and the canonical trace disagree
  on some value layout, so the 34 packages fail the comparison for reasons
  of print order. Mitigation: under `full` policy the tool compares apme's
  present layout until OQ-00001 is answered; the canonical form is written
  beside it, not instead of it.
- Apalache's exit codes and trace location change with its version.
  Mitigation: the adapter tests run on captured output of the pinned
  version, as apme's do.

## Entry work

Not yet written. At entry: the decision on the canonical trace's value
layout, and the acceptance criteria above made exact with the commits the
comparison uses.

## Completion evidence at roadmap level

The two comparisons agree; the owner has the word.

## Evidence

- apme `internal/tlamodels/check/outcome.go` lines 36–63 and
  `internal/tlamodels/tlc/tlc.go` lines 177–229 at `32563c1`.
- nomos `tla/scripts/run-models.sh` lines 78–110 at `73ce4f8`.
