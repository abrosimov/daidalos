---
note_id: "20261031180100019"
created: 2026-10-31
language: en
type: note
subtype: invariant
retention: active
aliases:
  - "INV-00019"
predicate: '∀ r ∈ R, e ∈ Exec(r): e.check.tool = PLUSCAL ∧ ¬e.timedOut ⇒ (e.observed.class = CURRENT ⇔ Normalise(Translate(text(e.check.module))) = Normalise(text(e.check.module)))'
severity: high
status: checked
supersedes: []
superseded_by: []
anchored_by:
  - "pluscal-reader-compares-byte-for-byte"
authorship: agent
assistant: claude-fable-5-1
---
# INV-00019 — A committed PlusCal translation regenerates unchanged

## Statement

For every module declared PlusCal, translating its committed text with the
pinned translator gives text equal to the committed module after one fixed
normalisation applied to both sides; a module that is not equal is stale and
its translation check fails.

## Why it must hold

A stale translation is checked against the wrong specification: the
algorithm the author reads is not the one TLC explores (nomos
`§translation`). [[REQ-00037-translate-pluscal-without-touching-other-files-and-detect-stale-translations]].

## Violation signals

A translation check passes on a module whose algorithm gained a label after
its last translation.

## Evidence

- nomos `51455e1`, `tla/scripts/check-translations.sh` (translate a copy,
  normalise, `cmp`).
