---
note_id: 20261022215004
created: 2026-10-22
language: en
type: note
subtype: concept-detail
retention: active
concept: "[[tla-toolkit]]"
status: wip
authorship: agent
assistant: claude
source_refs: []
fpf_patterns:
  - "C.11"
  - "SYSE.31"
---
# Cost and measurement

Card: [[a-full-gate-costs-more-than-a-runner-can-carry]]. The tool does not
optimise ahead of a measurement; it makes cost visible and answers the card's
probe with the cheapest change that meets it.

**Measured, always.** Every run record carries states, depth and the tool
invoked; `profile` adds wall time per check and the tools' own profiles
(Apalache rule and SMT profiles, TLC coverage and statistics). Ordinary
records carry no times so that two runs of one commit compare equal.

**Designed, not optimised.** One check is one tool run. An induction step
is one Apalache run with every conjunct in `--inv`; on a violation the
conjuncts rerun one by one until the first violation, which the record
names ([[one-check-is-one-run-and-an-induction-step-is-one-apalache-run]]).
Jobs default to half the cores; a kept kind runs with one worker; one
Apalache check at a time when memory allows no more; long checks first, by
recorded runtime.

**Exit.** Time is a constraint, not an objective. A tier has a budget: the
job timeout on a named runner with named pins. The probe of PC-00002 is
binary: the first adopter's full gate fits the budget or it does not, with
every outcome unchanged check for check. What is protected is the
equivalence table ([[adopting-the-tool]]): a change that alters one
outcome, loses the violated conjunct's name or breaks a trace's
reproducibility is not a candidate, whatever it saves. [[full-gate-stage]]
runs the gate as designed above; if it fits, the stage stops. If it does
not, `profile` names where the time goes, and one change at a time is
tried against the probe, never against a delta: a change stays only if the
gate then fits, or if it is simpler by construction regardless of time, as
one run per step is. There is no threshold of "enough improvement" because
none would be the same for another model or another runner.