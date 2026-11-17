---
note_id: "20261031200100028"
created: 2026-10-31
language: en
type: note
subtype: invariant
retention: active
aliases:
  - "INV-00028"
predicate: '∀ m ∈ M: (∀ mod ∈ Modules(m): (mod.pluscal ⇔ HasAlgorithm(mod)) ∧ (mod.pluscal ⇒ ∃ c ∈ Checks(m): c.tool = PLUSCAL ∧ c.module = mod.path)) ∧ (∀ c ∈ Checks(m): c.tool = PLUSCAL ⇒ module(c).pluscal)'
severity: high
status: checked
supersedes: []
superseded_by: []
anchored_by:
  - "validation-matches-the-pluscal-flag"
authorship: agent
assistant: claude-fable-5-1
---
# INV-00028 — The PlusCal flag matches the module, and every PlusCal module is checked for staleness

## Statement

A module is declared PlusCal exactly when it contains an algorithm; every
module declared PlusCal is the module of at least one translation check;
and a translation check names a module declared PlusCal.

## Why it must hold

A PlusCal module whose translation is never compared can lag its algorithm,
and every other check then runs against the wrong specification
([[INV-00019-a-committed-pluscal-translation-regenerates-unchanged]]). A
flag that disagrees with the module either skips that comparison or runs it
on a module without an algorithm. Rule R14 of
[[product-specification-model-rules]] states the flag in both directions;
the requirement of a translation check follows from "nothing is skipped"
([[D-008-every-check-declares-its-expected-outcome]],
[[D-038-a-check-carries-exactly-the-options-of-its-tool-and-mode]]).

## Violation signals

Validation reports a module with `--algorithm` declared without `pluscal`,
a module declared `pluscal` with none, or a PlusCal module no check of
tool PlusCal names.

## Evidence

- nomos `51455e1`, `tla/scripts/check-translations.sh` (detects
  `--algorithm` and compares every PlusCal module), as cited by
  [[product-specification-model-rules]].
