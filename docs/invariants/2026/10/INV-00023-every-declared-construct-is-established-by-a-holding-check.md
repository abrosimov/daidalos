---
note_id: "20261031180100023"
created: 2026-10-31
language: en
type: note
subtype: invariant
retention: active
aliases:
  - "INV-00023"
predicate: '(∀ m ∈ M, k ∈ Unestablished(m): ∃ f ∈ Findings(m): f.subject = k.name) ∧ (∀ r ∈ R: Selected(r) = Checks(r.model) ∧ Unestablished(r.model) ≠ {} ⇒ ¬r.succeeded)'
severity: medium
status: checked
supersedes: []
superseded_by: []
anchored_by:
  - "validation-reports-unestablished-constructs"
authorship: agent
assistant: claude-fable-5-1
---
# INV-00023 — Every declared construct is established by at least one holding check

## Statement

Every construct a manifest declares is named by at least one check whose
expected outcome is holds; a construct no such check names is reported, and
a judged run of every check fails while one exists.

## Why it must hold

A construct is a claim of the concept the model must establish; without the
rule, removing its last check leaves the claim in the manifest with nothing
behind it. It is a criterion of apme's gate.
[[REQ-00035-report-constructs-no-holding-check-establishes]].

## Violation signals

A judged run of `'*'` passes on a manifest with a construct no holding check
lists.

## Evidence

- apme `master` `8f3a049`, `tla-models/README.md`: "`verify` fails when ...
  a construct has no check that holds".
