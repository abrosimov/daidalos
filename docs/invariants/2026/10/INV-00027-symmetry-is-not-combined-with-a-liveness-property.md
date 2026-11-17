---
note_id: "20261031200100027"
created: 2026-10-31
language: en
type: note
subtype: invariant
retention: active
aliases:
  - "INV-00027"
predicate: '∀ m ∈ M, c ∈ Checks(m): c.tool = TLC ∧ cfg(c).symmetry ≠ ⊥ ⇒ cfg(c).liveness = {}'
severity: high
status: checked
supersedes: []
superseded_by: []
anchored_by:
  - "validation-refuses-symmetry-with-liveness"
authorship: agent
assistant: claude-fable-5-1
---
# INV-00027 — Symmetry is not combined with a liveness property

## Statement

A TLC check whose configuration declares a symmetry set checks no liveness
property under that configuration.

## Why it must hold

TLC's symmetry reduction can hide a violation of a liveness property, so a
check combining the two can pass when the property fails: the false pass
the owner forbids ([[D-008-every-check-declares-its-expected-outcome]]).
Rule R12 of [[product-specification-model-rules]] states it, taken from
nomos's `§symmetry`; this note is the invariant validation checks.

## Violation signals

Validation reports a TLC check whose configuration has both a `SYMMETRY`
line and a `PROPERTY` naming a temporal formula.

## Evidence

- nomos `51455e1`, `tla/skeleton/CHECKLIST.md` (`§symmetry`), as cited by
  [[product-specification-model-rules]].
