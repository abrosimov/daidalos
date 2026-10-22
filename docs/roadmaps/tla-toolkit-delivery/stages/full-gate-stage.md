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

- Every check agrees, kept packages included.
- The gate fits the tier's budget (job timeout, runner and pins named at
  entry), reproduced twice; one Apalache run per step on the passing path.
- A failing step names the violated conjunct.

## Risks

The second pass disagrees with the first: both are recorded and the
disagreement is a deviation. TLAPS absent on `linux/arm64`: `doctor` says
so; a check needing an absent back end is a deviation, not a skip. The
probe is not met by design alone: changes are tried one at a time against
the probe, and a change that does not make the gate fit is not kept for
being faster.

## Decision at entry

The budget: runner, pins and timeout; the order of changes to try if the
probe is not met.

## Entry work

Not yet written.
