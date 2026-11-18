---
note_id: "20261031180100024"
created: 2026-10-31
language: en
type: note
subtype: invariant
retention: active
aliases:
  - "INV-00024"
predicate: '∀ m ∈ M, c1, c2 ∈ Checks(m): c1.id = c2.id ⇒ c1 = c2'
severity: medium
status: checked
supersedes: []
superseded_by: []
anchored_by:
  - "validation-refuses-duplicate-check-ids"
authorship: agent
assistant: claude-fable-5-1
---
# INV-00024 — Check ids are unique within a manifest

## Statement

No two checks of one manifest share an id; the id is the key under which
records, kept counterexamples, derived traces and anchors refer to a check.

## Why it must hold

A kept counterexample file is named by the check id, and a record is ordered
by it; two checks with one id would overwrite each other's evidence. Renaming
an id is a change the author makes on purpose, with its kept files.
[[product-specification-model-directory]].

## Violation signals

Validation accepts a manifest with a duplicate id.

## Evidence

- apme `master` `8f3a049`, `proto/apme/tlamodels/v1/counterexample.proto`:
  `counterexamples/<check id>.json`.
