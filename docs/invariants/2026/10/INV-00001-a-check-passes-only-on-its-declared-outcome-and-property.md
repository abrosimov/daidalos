---
note_id: "20261031180100001"
created: 2026-10-31
language: en
type: note
subtype: invariant
retention: active
aliases:
  - "INV-00001"
predicate: '∀ r ∈ R, e ∈ Exec(r): (e.timedOut ⇔ e.verdict = INCONCLUSIVE) ∧ (e.verdict = PASS ⇒ Matches(e))'
severity: critical
status: checked
supersedes: []
superseded_by: []
anchored_by:
  - "judge-passes-only-on-the-declared-outcome-and-property"
  - "mutation-suite-is-never-judged-pass"
  - "smoke-mutations-are-never-judged-pass"
authorship: agent
assistant: claude-fable-5-1
---
# INV-00001 — A check passes only on its declared outcome and property

## Statement

A check's verdict is pass only when the observed outcome class equals the
declared one and, for an expected violation that names a property, the set
of properties the tool reports as violated is exactly that one property.
Any other observation — no violation, another class, another or an extra
property, an error — is fail, except a timeout, which is inconclusive.

## Why it must hold

It is the owner's discipline
([[D-008-every-check-declares-its-expected-outcome]]): a required violation
that does not occur is a deviation, never a pass. If a judged run accepted a
near match, a contrast could stop failing for the wrong reason and still
read green. Rule R9 of [[product-specification-model-rules]] and
[[REQ-00019-run-declared-checks-and-judge-their-outcomes]] state it for the
specification; [[D-028-the-expected-outcome-vocabulary-read-from-exit-code-and-report]]
makes it readable.

## Violation signals

A record whose check reads pass while its observed class or named property
differs from the expected one; a mutation fixture (violation removed,
property renamed, a second property violated) judged pass.

## Evidence

- apme `master` `8f3a049`, `internal/tlamodels/check/outcome.go`: `Judge`
  compares the class for every check but the name only for invariants.
- tlaplus/tlaplus master `090e85c`, `tlc2/output/MP.java` (fetched
  2026-10-31): TLC can report several temporal properties in one message.
