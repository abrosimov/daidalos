---
note_id: "20261031180100016"
created: 2026-10-31
language: en
type: note
subtype: invariant
retention: active
aliases:
  - "INV-00016"
predicate: '∀ m ∈ M, ps, c ∈ Checks(m), o: LET a ≜ m ⊕ [status ↦ ACTIVE] IN Select(m, ps) = Select(a, ps) ∧ Inv(m, c) = Inv(a, c) ∧ Judge(m, c, o) = Judge(a, c, o)'
severity: high
status: checked
supersedes: []
superseded_by: []
anchored_by:
  - "held-checks-judged-as-active-ones"
authorship: agent
assistant: claude-fable-5-1
---
# INV-00016 — Checks of a held model run and are judged exactly as an active model's

## Statement

A judged run selects, runs and judges the checks of a held model by the same
rules as those of an active model; the status changes how results are
labelled, never whether or how a check runs.

## Why it must hold

"Nothing is skipped" ([[D-008-every-check-declares-its-expected-outcome]]):
a held model whose checks were skipped would drift without anyone seeing it,
and promoting it to active would then start from an unknown state.
[[REQ-00019-run-declared-checks-and-judge-their-outcomes]].

## Violation signals

A record of a held model with fewer checks than its manifest declares, or a
check of a held model judged pass on an outcome that fails the same check in
an active model.

## Evidence

- nomos `51455e1`, `Taskfile.yml` `tla:check-held`: held models run their
  checks and expected violations.
