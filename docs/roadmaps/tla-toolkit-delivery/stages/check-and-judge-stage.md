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
  - "C.11"
---
# Stage 03 — Checks judged against their declared outcomes

## Objective

TLC and Apalache checks run, every outcome is judged against the declared
one, run records are written, counterexamples follow the directory's policy,
and the smaller adopter's gate reports its outcomes through daidalos.

## Scope

In: the two `check` adapters with reproducible flags and exact-message
confirmation of a violated property; the judge; run records; the canonical
trace and the policies `full`, `digest`, `none`; `trace`; the single package
writer; `check <patterns>` and `tier full`. Out: TLAPS, profiling.

## Inputs

[[the-command-set]], [[counterexamples]],
[[a-check-that-passes-for-the-wrong-reason]].

## Checked by

- The smaller adopter: every lane agrees, plus the translation row.
- The larger adopter's TLC checks agree on outcome, violated property,
  states and depth.
- Deviation fixtures: a witness that holds, the wrong property violated, a
  timeout, a tool error.

## Risks

An adopter's byte-for-byte packages and the canonical trace differ in
layout: under `full` the tool compares the adopter's present layout until
OQ-00001 is answered. A tool's exit codes or trace location change with its
version: adapter tests run on captured output of the pinned version.

## Decision at entry

The canonical trace's value layout; the commits the comparisons use.

## Entry work

Not yet written.
