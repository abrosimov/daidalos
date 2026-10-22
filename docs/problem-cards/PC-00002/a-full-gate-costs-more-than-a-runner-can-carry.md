---
note_id: 20261022214002
created: 2026-10-22
language: en
type: note
subtype: problem-card
retention: active
aliases:
  - "PC-00002"
status: observed
severity: high
likelihood: high
entity_of_concern: "[[a-check-run]]"
affects:
  - "[[performance-by-design]]"
  - "[[a-cheap-tier-per-pull-request-and-a-full-tier-weekly]]"
  - "[[gate-and-performance-stage]]"
fpf_patterns:
  - "C.22.2"
authorship: agent
assistant: claude
---
# PC-00002 — A full gate costs more than a hosted runner can carry

## Problem

**Signal.** apme measured its full gate at about 82 minutes of wall time
with two checks at once on four cores: 9,400 seconds of check time, of
which the 17 Apalache induction-step runs `kernel.L.step.*` took about
7,400 seconds (79 %), `kernel.L.step.FailedIsOver` alone 2,263 seconds, and
`admission.Q1.retries` under TLC 954 seconds (10 %); the other 160 checks
took about 1,000 seconds. On a two-core hosted runner the runner's default
is one job, so the same gate is about 2.6 hours serial. apme answered with
D-00064: the full gate runs weekly and by hand, pull requests check only
the runner, SANY and the formats.

**Entity of concern.** [[a-check-run]]: what one declared check costs to
run and how the runner schedules many of them. The model's own cost (the
size of the induction state, the liveness of `admission.Q1.retries`) is
apme's and stays in apme's PC-00011.

**Claim family.** Actual condition, observed in apme; anticipated for any
directory with an inductive invariant checked by Apalache conjunct by
conjunct. The cause named in apme's measurement note is the runner's: it
splits the invariant into one Apalache run per conjunct because it cannot
tell apart the violations of several `--inv` arguments, so one induction
step is 17 JVM starts, 17 SMT contexts and 17 encodings of the same
`IndInit`.

**Why not a wish.** The minutes are measured, the cause is located in the
runner, and a tool that runs one Apalache invocation per induction step and
names the violated conjunct only on failure either beats the measurement
or does not.

**Acceptance probe.** apme's full gate, run through daidalos on a two-core
hosted runner with the same 179 checks and the same outcomes, finishes well
inside the job timeout; the per-check record shows one Apalache run per
induction step; a run of the cheap tier on a non-model change finishes in
minutes.

**Honest next use.** Input to [[performance-by-design]] and to
[[gate-and-performance-stage]].

## Signals

- A check whose wall time exceeds the tier's budget in a run record.
- A second repository whose induction step is split per conjunct.
- The weekly gate skipped because it did not fit.

## Resolution paths

1. **DEFAULT — fix the runner's cost, measure, then the model's.** One
   Apalache run per step with all conjuncts, naming the violated one on
   failure by a second run of the failed conjuncts only; a reused JVM or
   Apalache's server mode where it is stable; profiling commands that
   attribute time per check and per Apalache rule; a scheduler that fits
   two cores ([[one-apalache-run-per-induction-step-and-a-reused-jvm]]).
2. **Buy the time: a self-hosted runner only.** Hides the cost and leaves
   every hosted run red; the owner allows a self-hosted runner for the full
   tier but did not make it a condition.
3. **Weaken the induction step.** Rejected by [[every-check-declares-the-outcome-it-must-report]]
   and by apme's own gate rules.

## Register

| Date | Observation | Status after |
| --- | --- | --- |
| 2026-10-22 | card opened with the plan | observed |
