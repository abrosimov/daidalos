---
note_id: "20261031180100015"
created: 2026-10-31
language: en
type: note
subtype: invariant
retention: active
aliases:
  - "INV-00015"
predicate: '∀ m ∈ M: m.status = HELD ⇒ ({a ∈ Anchors(m) : a.relation = EVIDENCES} = {} ∧ ∀ o ∈ Outputs(m): o.status = HELD)'
severity: high
status: checked
supersedes: []
superseded_by: []
anchored_by:
  - "validation-refuses-evidences-in-a-held-model"
  - "held-listing-reads-as-held"
authorship: agent
assistant: claude-fable-5-1
---
# INV-00015 — A held model carries no evidence link, and every result of it reads as held

## Statement

A model whose status is held has no `evidences` anchor in its manifest, and
every listing, verdict and record of its checks carries the held status.

## Why it must hold

A reader who sees a pass without the status takes a candidate for evidence
of an accepted contract — the confusion nomos's held rules prevent
([[D-019-held-and-active-are-declared-per-model]],
[[REQ-00022-report-held-and-active-status]]).

## Violation signals

Validation accepts an `evidences` anchor above a check of a held model; a
record of a held model without the held status.

## Evidence

- nomos `51455e1`, `tla/skeleton/CHECKLIST.md` (`§relations`) and
  `tla/skeleton/manifest.txtpb.template`.
