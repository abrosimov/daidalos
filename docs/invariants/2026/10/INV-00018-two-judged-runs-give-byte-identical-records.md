---
note_id: "20261031180100018"
created: 2026-10-31
language: en
type: note
subtype: invariant
retention: active
aliases:
  - "INV-00018"
predicate: '∀ r1, r2 ∈ R: (content(r1.model) = content(r2.model) ∧ r1.patterns = r2.patterns ∧ r1.update = r2.update ∧ r1.image = r2.image) ⇒ (bytes(record(r1) ⊕ [platform ↦ ⊥]) = bytes(record(r2) ⊕ [platform ↦ ⊥]) ∧ (r1.platform = r2.platform ⇒ bytes(record(r1)) = bytes(record(r2))))'
severity: high
status: checked
supersedes: []
superseded_by: []
anchored_by:
  - "judged-run-records-are-byte-identical"
  - "template-judged-twice-gives-byte-identical-records"
  - "smoke-template-judged-twice-gives-identical-records"
authorship: agent
assistant: claude-fable-5-1
---
# INV-00018 — Two judged runs of the same inputs give byte-identical records

## Statement

Two judged runs of the same model directory content, with the same image
version, on the same platform, produce run records that are equal byte for
byte; across the two platforms they differ only in the platform field.

## Why it must hold

Otto's verdict is worth citing only if an owner gets the same record on a
rerun ([[REQ-00020-write-the-record-of-a-run]],
[[REQ-00026-results-are-reproducible]],
[[REQ-00024-two-platforms-with-identical-tools]]). It requires one TLC worker
and a fixed seed for simulations, and no times in the record.

## Violation signals

The release pipeline's double run of the template shows any byte
difference.

## Evidence

- apme `master` `8f3a049`, `proto/apme/tlamodels/v1/results.proto`: ordered
  by id, no times, "so that two runs of one commit compare equal".
