---
note_id: "20261110120000433"
created: 2026-11-10
language: en
type: note
subtype: invariant
retention: active
aliases:
  - "INV-00033"
predicate: '∀ m ∈ M: m.policy = ⊥ ∧ ∀ c ∈ Checks(m): KeepsTrace(m, c) ⇔ c.expect.class ∈ Violation'
severity: high
status: checked
supersedes:
  - "[[INV-00014-a-model-with-an-expected-violation-declares-its-counterexample-policy]]"
superseded_by: []
anchored_by:
  - "manifest-declares-no-counterexample-policy"
  - "validation-refuses-a-counterexample-policy"
  - "every-expected-violation-keeps-its-counterexample"
authorship: agent
assistant: claude-fable-5-1
---
# INV-00033 — Every expected violation keeps its counterexample, and no manifest declares a policy

## Statement

A manifest declares no counterexample policy, and the tool applies none:
every check that expects a violation — whatever its kind — keeps its
counterexample under `counterexamples/<check id>.json`, and no check that
expects a holding outcome does. `KeepsTrace(m, c)` holds exactly when
`c.expect.class ∈ Violation`.

## Why it must hold

The predecessor made keeping a declared choice per model, so a witness or a
probe could be derived and its evidence vanish without a red run. The owner
withdrew the choice: one rule for every model, with no field a manifest
could use to opt out
([[D-046-the-trace-of-every-expected-violation-is-kept-in-the-repository-and-written-only-by-the-tool]]).
Rule R23 of [[product-specification-counterexample-rules]].

## Violation signals

Validation accepts a manifest with a `counterexamples` field or any other
field that switches keeping; a judged run passes a witness or a probe
without comparing its kept file; a derived trace of an expected violation
under `.build/` with no kept counterpart after a passing run.

## Evidence

- apme `master` `8f3a049`, `tla-models/README.md`: witnesses and probes are
  derived, contrasts and findings kept — the split this invariant removes.
- The owner's brief of 2026-11-10: the per-model policy is cancelled; the
  trace of every expected violation is kept.
