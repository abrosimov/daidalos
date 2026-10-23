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
  - "[[cost-and-measurement]]"
  - "[[a-cheap-tier-per-pull-request-and-a-full-tier-weekly]]"
  - "[[full-gate-stage]]"
fpf_patterns:
  - "C.22.2"
authorship: agent
assistant: claude
---
# PC-00002 — A full gate costs more than a hosted runner can carry

## Problem

**Signal.** apme's full gate: about 82 minutes wall time, two checks at once
on four cores; 9,400 s of check time, 7,400 s (79 %) in 17 Apalache
induction-step runs, 2,263 s in `kernel.L.step.FailedIsOver` alone, 954 s
(10 %) in `admission.Q1.retries`. On two cores with one job: about 2.6 hours.
apme answered with D-00064: full gate weekly and by hand.

**Entity.** [[a-check-run]]: what one check costs and how many are
scheduled. The model's own cost stays in apme's PC-00011.

**Claim family.** Observed in apme; anticipated for any directory with an
inductive invariant checked conjunct by conjunct. The cause is the runner's:
it splits the invariant because it cannot tell which `--inv` conjunct
Apalache reports, so one step is 17 JVM starts and 17 encodings of
`IndInit`.

**Not a wish.** The minutes are measured and the cause located; a tool with
one run per step either beats them or does not.

**Acceptance probe.** The floor of [[what-counts-as-better-for-a-verification-practice]]
on a two-core hosted runner: 179 equal outcomes, every violation named,
wall time within the job timeout; a cheap-tier run on a non-model change in
minutes.

**Next use.** [[cost-and-measurement]], [[full-gate-stage]].

## Signals

A check over its tier's budget; a second repository split per conjunct; a
weekly gate skipped for not fitting.

## Resolution paths

1. **Default: fix the runner's cost, measure, then the model's**
   ([[one-check-is-one-run-and-an-induction-step-is-one-apalache-run]]), judged by [[what-counts-as-better-for-a-verification-practice]].
2. A self-hosted runner only: hides the cost; allowed, not a condition.
3. Weaken the step: rejected by
   [[every-check-declares-the-outcome-it-must-report]].

## Register

| Date | Observation | Status after |
| --- | --- | --- |
| 2026-10-22 | card opened with the plan | observed |
