---
note_id: "20261126110000435"
created: 2026-11-26
language: en
type: note
subtype: invariant
retention: active
aliases:
  - "INV-00035"
predicate: '∀ u ∈ U: (Name(u) ++ ".tla") ∈ Top(u) ∧ {f ∈ Tree(u) : ext(f) ∈ {tla, cfg}} \ (Under(Own(u)) ∪ Generated) ⊆ Top(u) ∧ (∀ c ∈ Checks(u): c.module ∈ Top(u) ∧ (c.config = ⊥ ∨ (c.config ∈ Top(u) ∧ NamedAfter(c.config, c.module)))) ∧ (∀ f ∈ Top(u): ext(f) = cfg ⇒ ∃ c ∈ Checks(u): c.config = f) ∧ (∀ c1, c2 ∈ Checks(u): c1.config = c2.config ≠ ⊥ ⇒ c1.module = c2.module)'
severity: high
status: formal
supersedes:
  - "[[INV-00017-the-manifest-and-the-directory-name-the-same-files]]"
superseded_by: []
anchored_by: []
authorship: agent
assistant: claude-opus-5-5
---
# INV-00035 — A unit's files are placed and named for their role, and every configuration is checked

## Statement

Every unit holds its main module, named after the unit's directory, and
every `.tla` and `.cfg` file of the unit lies directly in the unit's
directory, except files under `approved/`, `unreviewed/` and `.daidalos/`
and files matching the tools' generated patterns (such as `*_TTrace_*`).
Every module and configuration a check names exists there; every
configuration is named by at least one check, is named after the module of
the checks that name it, and is not named by checks of two different
modules.

`U` is the set of units; `Name(u)` the name of unit `u`'s directory;
`Top(u)` the files directly in it; `Tree(u)` every file below it;
`Own(u)` its directories `approved/`, `unreviewed/` and `.daidalos/`;
`NamedAfter(f, m)` holds when configuration `f` is `<m>.cfg` or
`<m><Variant>.cfg` for module `m`.

## Why it must hold

A configuration nobody declared is never checked, and a declared one that
is missing makes a check fail for a reason unrelated to the model (nomos
`§configs`). Without the exception for generated files, one red
pass-through run would make validation fail. A unit's files are what the
tree holds rather than what the manifest lists, so a file's place and name
are how a reader and the tool tell its role; a configuration named after
one module and used by another would make the name lie
([[D-070-a-model-is-one-unit-directory-under-tla-named-after-its-main-module-and-daidalos-init-creates-one]];
rule R3 of [[product-specification-model-rules]]).

## Violation signals

Validation passes a unit with a `.cfg` no check names, a `.tla` or `.cfg`
in a subdirectory of the unit, a configuration named after a module other
than its checks' module, one configuration named by checks of two modules,
or a unit whose directory name matches no module in it; or validation
fails on a `*_TTrace_*` file TLC wrote.

## Evidence

- nomos `51455e1`, `tla/skeleton/CHECKLIST.md` (`§configs`); working copy
  of `tla/bounded_call/` with four `BoundedCall_TTrace_*.tla` files,
  ignored by `tla/.gitignore`, as read for the predecessor.
