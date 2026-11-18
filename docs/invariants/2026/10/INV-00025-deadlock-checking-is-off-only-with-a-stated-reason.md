---
note_id: "20261031180100025"
created: 2026-10-31
language: en
type: note
subtype: invariant
retention: active
aliases:
  - "INV-00025"
predicate: '∀ m ∈ M, c ∈ Checks(m): (c.tool = TLC ⇒ (cfg(c).checkDeadlock = FALSE ⇔ c.deadlockReason ≠ ⊥)) ∧ (c.tool = APALACHE ⇒ (c.apalache.deadlock = IGNORE ⇔ c.deadlockReason ≠ ⊥)) ∧ (c.tool ∉ {TLC, APALACHE} ⇒ c.deadlockReason = ⊥) ∧ (c.expect.class = DEADLOCK ⇒ c.deadlockReason = ⊥)'
severity: high
status: checked
supersedes: []
superseded_by: []
anchored_by:
  - "validation-requires-a-reason-for-deadlock-off"
authorship: agent
assistant: claude-fable-5-1
---
# INV-00025 — Deadlock checking is off only with a stated reason, and from one source

## Statement

A check runs with deadlock checking on unless its declaration states why it
is off; for a TLC check the setting comes from its configuration alone and
the manifest holds only the reason, so the two cannot disagree.

## Why it must hold

TLC checks deadlock by default and an intended end state then reads as a
defect, while a silent `CHECK_DEADLOCK FALSE` hides a real deadlock (nomos
`§deadlock`). Two places for one setting is the duplication D-017 removes for
properties. [[D-033-a-tlc-checks-deadlock-setting-lives-in-its-configuration]].

## Violation signals

Validation accepts a TLC configuration with `CHECK_DEADLOCK FALSE` and no
reason in the manifest, or a manifest deadlock value that contradicts the
configuration.

## Evidence

- nomos `51455e1`: `CHECK_DEADLOCK FALSE` in 92 of 106 configurations under
  `tla/*/`; `tla/skeleton/CHECKLIST.md` (`§deadlock`).
- apme `master` `8f3a049`: `deadlock` and `deadlock_reason` in
  `catalogue.proto`, rendered as TLC's `-deadlock` flag (`tlc.go`).
