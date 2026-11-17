---
note_id: "20261031180100004"
created: 2026-10-31
language: en
type: note
subtype: invariant
retention: active
aliases:
  - "INV-00004"
predicate: '∀ m ∈ M, c ∈ Checks(m): Named(c) ⇒ c.expect.violates ∈ Checked(c)'
severity: critical
status: checked
supersedes: []
superseded_by: []
anchored_by:
  - "validation-requires-a-violated-property-the-run-checks"
authorship: agent
assistant: claude-fable-5-1
---
# INV-00004 — An expected violation names a property its run checks

## Statement

Every expected violation other than a deadlock or a TLC assertion names the
property that must be violated, and that property is among those the run
actually checks: an `INVARIANT` or `PROPERTY` of the check's configuration
or a named `ASSUME` of its module, an `inv` or temporal property of its
Apalache options, or the assertion of its Apalache test.

## Why it must hold

A property that the run does not check cannot be violated, so a check
expecting its violation can only fail — or, under a looser judge, pass on
some other violation. nomos records this as `§lanes` and its
`§property` trap produced a false record on 2026-09-03. Rule R7 of
[[product-specification-model-rules]].

## Violation signals

Validation accepts a check whose `violates` names a property absent from
its configuration or Apalache options.

## Evidence

- nomos `51455e1`, `tla/skeleton/CHECKLIST.md` (`§lanes`, `§property`).
