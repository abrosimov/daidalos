---
note_id: "20261031180100017"
created: 2026-10-31
language: en
type: note
subtype: invariant
retention: active
aliases:
  - "INV-00017"
predicate: '∀ m ∈ M: ListedPaths(m) ⊆ Dir(m) ∧ {f ∈ Dir(m) : ext(f) ∈ {tla, cfg}} \ (Under(Reserved) ∪ Generated) ⊆ ListedPaths(m)'
severity: high
status: superseded
supersedes: []
superseded_by:
  - "[[INV-00035-a-units-files-are-placed-and-named-for-their-role-and-every-configuration-is-checked]]"
anchored_by:
  - "validation-matches-the-directory-and-the-manifest"
authorship: agent
assistant: claude-fable-5-1
---
# INV-00017 — The manifest and the directory name the same modules and configurations

## Statement

Every module and configuration the manifest names exists; every `.tla` and
`.cfg` file in the model directory is named by the manifest, except files
under the two reserved directories and files matching the tools' generated
patterns (such as `*_TTrace_*`).

## Why it must hold

A configuration nobody declared is never checked, and a declared one that is
missing makes a check fail for a reason unrelated to the model (nomos
`§configs`). Without the exception for generated files, one red pass-through
run would make validation fail. Rule R3 of
[[product-specification-model-rules]].

## Violation signals

Validation passes a directory with an undeclared `.cfg`, or fails on a
`*_TTrace_*` file TLC wrote.

## Evidence

- nomos `51455e1`, `tla/skeleton/CHECKLIST.md` (`§configs`); working copy of
  `tla/bounded_call/` with four `BoundedCall_TTrace_*.tla` files, ignored by
  `tla/.gitignore`.
