---
note_id: "20261031180100003"
created: 2026-10-31
language: en
type: note
subtype: invariant
retention: active
aliases:
  - "INV-00003"
predicate: '(∀ m ∈ M, c ∈ Checks(m): c.expect.class ∈ Holding ∪ Violation) ∧ (∀ r ∈ R: Exec(r) ≠ {} ⇒ Findings(r.model) = {})'
severity: critical
status: checked
supersedes: []
superseded_by: []
anchored_by:
  - "check-declares-one-expected-outcome"
  - "validation-refuses-a-check-without-one-expected-outcome"
authorship: agent
assistant: claude-fable-5-1
---
# INV-00003 — Every check declares exactly one expected outcome

## Statement

Every check in a manifest declares exactly one expected outcome from the
vocabulary; there is no default value and no "unknown". A manifest with a
check lacking it is refused by validation before anything runs.

## Why it must hold

Without a declared outcome the judge has nothing to compare with, and a
default would silently decide what an author did not.
`tlaplus/Examples` allows `unknown`; the owner's rule does not
([[D-008-every-check-declares-its-expected-outcome]]). Rule R6 of
[[product-specification-model-rules]];
[[REQ-00017-validate-a-model-directory]].

## Violation signals

A check that runs although its manifest entry has no expected outcome; a
record whose expected-outcome field is empty.

## Evidence

- `tlaplus/Examples` `manifest-schema.json` (fetched 2026-10-31 by the
  specification, [[product-specification-research]]): `result` admits
  `unknown`.
