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
# Stage 04 — The full gate within a two-core budget

## Objective

apme's full gate runs through daidalos on a two-core hosted runner with the
same 179 outcomes inside the job timeout: one Apalache run per induction
step, JVM reuse where measured faster, `profile`, a two-core scheduler, and
TLAPS as the last adapter.

## Scope

In: the batched step with a per-conjunct second pass on failure; `jvm`
`per-check` against `server`, measured; `profile`; the scheduler; the
`tlapm` adapter and `prove`. Out: apme's model work (induction state,
`FailedIsOver`, `admission.Q1.retries`).

## Inputs

[[performance-by-design]], [[a-full-gate-costs-more-than-a-runner-can-carry]],
[[one-apalache-run-per-induction-step-and-a-reused-jvm]].

## Checked by

- apme: 179 agreements, packages included.
- The gate's minutes on two cores against PC-00011's 82 on four; the target
  fixed at entry; one Apalache run per step on the passing path.
- A failing step names the violated conjunct.

## Risks

Server mode too unstable for a gate: it stays an option; batching alone
removes most of the measured cost. Second pass disagrees with the first: both
are recorded and the disagreement is a deviation. TLAPS absent on
`linux/arm64`: `doctor` says so; a check needing an absent back end is a
deviation, not a skip.

## Decision at entry

Server mode, a long-lived JVM or one per check, with the measurements; the
timing target.

## Entry work

Not yet written.
