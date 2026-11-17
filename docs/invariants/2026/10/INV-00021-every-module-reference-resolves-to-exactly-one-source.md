---
note_id: "20261031180100021"
created: 2026-10-31
language: en
type: note
subtype: invariant
retention: active
aliases:
  - "INV-00021"
predicate: '∀ m ∈ M: (∀ c ∈ Checks(m), n ∈ Refs(c): Cardinality(Candidates(n, m, c.tool)) = 1) ∧ (∀ mod ∈ Modules(m): moduleName(mod.path) ∉ RegistryNames) ∧ (∀ f1, f2 ∈ ListedPaths(m) ∪ m.deps: moduleName(f1) = moduleName(f2) ⇒ f1 = f2)'
severity: high
status: checked
supersedes: []
superseded_by: []
anchored_by:
  - "validation-resolves-each-module-to-one-source"
authorship: agent
assistant: claude-fable-5-1
---
# INV-00021 — Every module a model uses resolves to exactly one source

## Statement

Every name a model's modules `EXTENDS` or `INSTANCE`s resolves, for the tool
of each check that uses it, to exactly one file: a module the manifest lists,
a declared source dependency, a standard module, or a module of a declared
library that serves that tool. No two candidates share a name.

## Why it must hold

The tools' lookup order lets a model's own file shadow a library module
silently, and flat staging of several directories lets two files of one name
overwrite each other; either way a check runs a specification other than the
one the author reviewed.
[[REQ-00036-resolve-modules-across-listed-directories-and-dependencies]],
[[D-034-the-registry-states-which-tools-each-library-serves]].

## Violation signals

Validation accepts two listed modules with the same name in different
directories, or a module named like a registry module.

## Evidence

- Apalache `running.md` (fetched 2026-10-31): lookup by working directory,
  main file's directory, Apalache's library, standard modules.
- nomos `51455e1`, `scripts/hosting_vectors.py` (`stage_sources` refuses a
  file-name collision).
