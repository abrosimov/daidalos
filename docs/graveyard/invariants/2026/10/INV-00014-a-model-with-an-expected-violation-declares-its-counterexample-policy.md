---
note_id: "20261031180100014"
created: 2026-10-31
language: en
type: note
subtype: invariant
retention: buried
aliases:
  - "INV-00014"
predicate: '∀ m ∈ M: ((∃ c ∈ Checks(m): c.expect.class ∈ Violation) ⇒ m.policy ≠ ⊥) ∧ (m.policy ≠ ⊥ ⇒ m.policy ∈ Implemented)'
severity: high
status: superseded
supersedes: []
superseded_by:
  - "[[INV-00033-every-expected-violation-keeps-its-counterexample-and-no-policy-is-declared]]"
anchored_by: []
authorship: agent
assistant: claude-fable-5-1
---
# INV-00014 — A model with an expected violation declares its counterexample policy

## Statement

Every manifest with at least one check expecting a violation declares a
counterexample policy; the tool supplies none by default and refuses a
policy the running version does not implement.

## Why it must hold

The owner asked that the tool not decide apme's OQ-00032 by default; a
silent default would decide it for every model
([[D-021-each-model-declares-its-counterexample-policy]]). Rule R23 of
[[product-specification-model-rules]].

## Violation signals

Validation passes a manifest with a contrast and no policy, or a judged run
applies a policy no manifest named.

## Evidence

- Owner's plan prompt `tla-toolkit-plan-prompt.md` (iCloud Drive, read
  2026-10-31), "What the plan must settle", item 4.
