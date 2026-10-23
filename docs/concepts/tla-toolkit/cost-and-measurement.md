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

Card: [[a-full-gate-costs-more-than-a-runner-can-carry]]. The gate's cost and
fit are coordinates C-8 and C-9 of
[[what-counts-as-better-for-a-verification-practice]]; this note states only
the design.

**Measured, always.** Every run record carries states, depth and the tool
invoked; `profile` adds wall time per check and the tools' own profiles.
Ordinary records carry no times so that two runs of one commit compare
equal.

**Designed once.** One check is one tool run; an induction step is one
Apalache run with every conjunct, rerun per conjunct only on a violation
([[one-check-is-one-run-and-an-induction-step-is-one-apalache-run]]). Jobs
default to half the cores; a kept kind runs with one worker; one Apalache
check at a time when memory allows no more; long checks first, by recorded
runtime.

**Judged by the frame.** [[full-gate-stage]] runs the first adopter's
full gate on the declared basis and reads C-9 against its budget with the
floors C-1 to C-6 held. Within budget it stops. Below the floor on wall time alone, `profile` names where the time
goes, and one change at a time is applied and re-evaluated on the same
basis; a change stays only if the floor is then met, with any cost to the
runner's simplicity named. Below the floor on any protected coordinate, the
change is wrong, not slow.
