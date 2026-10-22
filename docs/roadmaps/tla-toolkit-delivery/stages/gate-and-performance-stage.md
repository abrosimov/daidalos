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

At the end of this stage apme's full gate runs through daidalos on a
two-core hosted runner with the same 179 outcomes inside the job timeout:
one Apalache run per induction step, a reused JVM where it pays, profiling
that attributes time per check, a scheduler that fits two cores, and TLAPS
as the last adapter.

## Scope

In:

- the batched induction step: all conjuncts in one Apalache run, the
  violated conjunct named by a second run of the failed conjuncts only
- JVM reuse: Apalache's server mode where the pinned version supports it
  stably, otherwise one JVM per check with the warm classpath; measured,
  not assumed
- `profile`: per-check wall time, Apalache rule profile where its options
  give one, TLC statistics
- a two-core scheduler: jobs and TLC workers chosen from the manifest and
  the host, long checks first
- the TLAPS adapter and the `prove` command

Out:

- changes to apme's model (the induction state, `FailedIsOver`, the
  liveness of `admission.Q1.retries`): those stay in apme's PC-00011

## Deliverable

The batched Apalache adapter, the scheduler, `profile`, `prove`; apme's
gate reproduced and timed.

## Inputs from the concept

[[performance-by-design]]; [[a-full-gate-costs-more-than-a-runner-can-carry]];
[[one-apalache-run-per-induction-step-and-a-reused-jvm]].

## Ordering

Waits on the check stage. May run beside the distribution stage. The
migration waits on it.

## How the result is checked

- The migration comparison for apme: 179 agreements, kept packages
  included.
- The timing: the full gate on a two-core hosted runner, measured by
  `profile`, against PC-00011's 82 minutes on four cores; the stage fixes
  the target at entry, and the per-check record shows one Apalache run per
  induction step on the passing path.
- A failing induction step names the violated conjunct in its run record.

## What it risks

- Apalache's server mode is not stable enough to carry a gate. Mitigation:
  JVM reuse is an option the manifest selects, and the batching alone
  removes most of the measured cost.
- Batching hides which conjunct failed and the second run disagrees with
  the first. Mitigation: the record keeps both runs; a disagreement is
  reported as a deviation.
- TLAPS on `linux/arm64` is unavailable in the pinned release. Mitigation:
  `doctor` and the image report the back ends found; a check that needs an
  absent back end is a deviation, not a skip.

## Entry work

Not yet written. At entry: the decision between server mode, a long-lived
JVM and one JVM per check, with the measurements that decide it, and the
timing target.

## Completion evidence at roadmap level

The three checks above; the owner has the word.

## Evidence

- apme `docs/problem-cards/PC-00011/the-gate-takes-eighty-minutes-and-ci-runs-it-twice-per-commit.md`
  at `32563c1`: the measurement and its cause.
