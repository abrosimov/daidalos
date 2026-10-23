---
note_id: 20261022216104
created: 2026-10-22
language: en
type: note
subtype: roadmap-item
retention: active
status: planned
priority: high
roadmap: "[[plan]]"
stage_order: 4
depends_on:  - "[[check-and-judge-stage]]"
fpf_patterns:
  - "C.11"
  - "SYSE.31"
---
# Stage 04 — The full gate within budget

## Objective

The larger adopter's full gate runs through daidalos on a two-core hosted
runner with every outcome unchanged inside the job timeout, with TLAPS as
the last adapter.

## Scope

In: the induction step as one run with a per-conjunct second pass; the
scheduler; `profile`; the `tlapm` adapter and `prove`; then, only if the
probe is not met, measured candidates one at a time ([[cost-and-measurement]]).
Out: changes to the adopter's model.

## Inputs

[[cost-and-measurement]], [[a-full-gate-costs-more-than-a-runner-can-carry]],
[[one-check-is-one-run-and-an-induction-step-is-one-apalache-run]].

## Checked by

The evaluation of [[what-counts-as-better-for-a-verification-practice]] at its floor on
the basis declared at entry: every outcome equal, every violation named,
kept packages equal, wall time within the budget on two runs; one Apalache
run per step on the passing path.

## Risks

The second pass disagrees with the first: both are recorded and the
disagreement is a deviation. TLAPS absent on `linux/arm64`: `doctor` says
so; a check needing an absent back end is a deviation, not a skip. The
floor is not met by design alone: changes are tried one at a time on the
same basis, and a change that does not reach the floor is not kept for
being faster.

## Decision at entry

The basis: release, pins, runner, commit, budget; the order of changes to
try if the floor is not met.

## Entry work

Not yet written.
