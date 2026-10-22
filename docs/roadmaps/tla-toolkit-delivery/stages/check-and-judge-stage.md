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

TLC and Apalache checks run, every outcome is judged against the declared
one, run records are written, counterexamples follow the directory's policy,
and nomos's gate reports its 18 outcomes through daidalos.

## Scope

In: the two `check` adapters with apme's reproducibility flags and nomos's
exact-message confirmation; the judge; run records; the canonical trace and
the policies `full`, `digest`, `none`; `trace`; the single package writer;
`check <patterns>` and `tier full`. Out: batching, JVM reuse, profiling,
TLAPS.

## Inputs

[[the-command-set]], [[counterexamples]],
[[every-check-declares-the-outcome-it-must-report]],
[[a-check-that-passes-for-the-wrong-reason]].

## Checked by

- nomos: 18 agreements plus the translation row.
- apme: 157 TLC checks agree with `results.json` on outcome, violated
  property, states and depth; 22 Apalache checks agree on outcome and
  property, one run per conjunct as today.
- Deviation fixtures: a witness that holds, the wrong property violated, a
  timeout, a tool error.

## Risks

apme's byte-for-byte packages and the canonical trace differ in layout:
under `full` the tool compares apme's present layout until OQ-00001 is
answered, writing the canonical form beside it. Apalache's exit codes or
trace location change: adapter tests run on captured output of the pinned
version.

## Decision at entry

The canonical trace's value layout; the commits the comparisons use.

## Entry work

Not yet written.
