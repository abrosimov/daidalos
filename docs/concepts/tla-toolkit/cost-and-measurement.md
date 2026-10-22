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

**Exit.** The probe of PC-00002: the first adopter's full gate on a two-core
runner inside the job timeout with every outcome unchanged. Stage
[[full-gate-stage]] measures the gate as designed above and stops when the
probe is met. Only if it is not met are further candidates tried, one at a
time, each measured: a long-lived Apalache process over its server
protocol, a larger heap, a self-hosted runner. A candidate that does not
move the measurement is dropped.
