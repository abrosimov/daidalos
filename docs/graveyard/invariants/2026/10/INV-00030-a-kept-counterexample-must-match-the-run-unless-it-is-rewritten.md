---
note_id: "20261031200100030"
created: 2026-10-31
language: en
type: note
subtype: invariant
retention: buried
aliases:
  - "INV-00030"
predicate: '(∀ r ∈ R, e ∈ Exec(r): KeepsTrace(r.model, e.check) ∧ e.verdict = PASS ⇒ (r.update ∨ (Kept(r.model, e.check.id) ≠ ⊥ ∧ bytes(Kept(r.model, e.check.id)) = bytes(Package(e))))) ∧ (∀ m ∈ M: KeptIds(m) ⊆ {c.id : c ∈ Checks(m) ∧ KeepsTrace(m, c)})'
severity: critical
status: superseded
supersedes: []
superseded_by:
  - "[[INV-00034-a-kept-counterexample-must-match-the-run-structurally-unless-it-is-rewritten]]"
anchored_by: []
authorship: agent
assistant: claude-fable-5-1
---
# INV-00030 — A kept counterexample must match the run, unless the run rewrites it

## Statement

Under a policy that keeps traces, a contrast or a finding passes only when
its kept counterexample exists and equals, byte for byte, the package the
run produces, or when the run carries the explicit request to rewrite it.
Every file under `counterexamples/` belongs to a contrast or a finding of
the manifest whose trace the policy keeps.

## Why it must hold

A kept counterexample is the evidence a decision cites; if a changed or
missing one still read as pass, the evidence could change or vanish without
a red run, which is what keeping it is meant to prevent
([[D-021-each-model-declares-its-counterexample-policy]],
[[REQ-00021-keep-or-derive-counterexamples-by-declared-policy]]). A file no
keeping check owns is evidence of a renamed or removed check that nothing
compares any more ([[D-039-a-missing-or-unowned-kept-counterexample-is-a-failure]]).

## Violation signals

A record whose contrast reads pass while its kept file differs from the run
or is absent; a file under `counterexamples/` whose name is no check id of
the manifest, or the id of a witness or probe, or any file under a `DERIVED`
policy, accepted by validation.

## Evidence

- apme `master` `8f3a049`,
  `internal/tlamodels/counterexample/counterexample.go:131-154` (a missing
  package reads "is not kept", a differing one "differs from this run"; both
  fail the check) and `internal/tlamodels/check/run.go:79-87` (the
  comparison runs only after the outcome matched).
