---
note_id: "20261110120000434"
created: 2026-11-10
language: en
type: note
subtype: invariant
retention: active
aliases:
  - "INV-00034"
predicate: '(∀ r ∈ R, e ∈ Exec(r): e.check.expect.class ∈ Violation ∧ e.verdict = PASS ⇒ (r.update ∨ (Kept(r.model, e.check.id) ≠ ⊥ ∧ key(Kept(r.model, e.check.id)) = key(Package(e)) ∧ canon(trace(Kept(r.model, e.check.id))) = canon(trace(Package(e)))))) ∧ (∀ m ∈ M: KeptIds(m) ⊆ {c.id : c ∈ Checks(m) ∧ c.expect.class ∈ Violation})'
severity: critical
status: checked
supersedes:
  - "[[INV-00030-a-kept-counterexample-must-match-the-run-unless-it-is-rewritten]]"
superseded_by: []
anchored_by:
  - "validation-reports-orphan-kept-counterexamples"
  - "kept-counterexample-must-match-the-run-structurally"
authorship: agent
assistant: claude-fable-5-1
---
# INV-00034 — A kept counterexample must match the run structurally, unless the run rewrites it

## Statement

A check that expects a violation passes only when its kept counterexample
exists and equals the one the run produced — the same regression key, and
traces whose canonical forms are equal — or when the run carries the update
request. Every file under `counterexamples/` is named after a check of the
manifest that expects a violation; a file named after any other check, or
after no check, is an orphan.

`key(x)` is the regression key of counterexample `x` (observed class,
violated property names, state counts, trace length); `trace(x)` its trace;
`canon(t)` the canonical form of trace `t` under `<name>.trace.v0`
([[D-047-one-protobuf-family-carries-traces-evidence-vectors-and-journals]]).
Bytes are not compared.

## Why it must hold

A kept counterexample is the evidence a decision cites; if a changed or
missing one still read as pass, the evidence could change or vanish without
a red run. Comparing structure rather than bytes keeps a reprint of the same
values — a tool upgrade, a re-serialisation — from reading as a change,
which the predecessor's byte comparison could not
([[D-046-the-trace-of-every-expected-violation-is-kept-in-the-repository-and-written-only-by-the-tool]],
[[REQ-00038-keep-every-expected-violations-counterexample-and-compare-it-structurally]]).
A file no expected violation owns is either a renamed or removed check that
nothing compares any more, or the trace of an unexpected violation the
author has not yet owned or removed
([[D-039-a-missing-or-unowned-kept-counterexample-is-a-failure]]).

## Violation signals

A record whose contrast, finding, witness or probe reads pass while its kept
file differs in key or canonical trace, or is absent; two kept files of the
same check that differ only in whitespace or key order and are judged
different; a file under `counterexamples/` whose name is no check id of the
manifest, or the id of a check expecting a holding outcome, accepted by
validation without a finding.

## Evidence

- apme `master` `8f3a049`,
  `internal/tlamodels/counterexample/counterexample.go:131-154` (a missing
  package reads "is not kept", a differing one "differs from this run";
  both fail the check) and `internal/tlamodels/check/run.go:79-87` (the
  comparison runs only after the outcome matched).
- apme `master` `8f3a049`,
  `docs/open_questions/whether-a-counterexamples-trace-is-kept-or-derived.md`:
  one unrelated change rewrote twenty-five byte-compared packages whose
  states and actions were identical.
