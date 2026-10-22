---
note_id: 20261022211009
created: 2026-10-22
language: en
type: note
subtype: decision
retention: active
aliases:
  - "D-00009"
status: accepted
supersedes: []
superseded_by: []
fpf_patterns: []
---
# D-00009 — The documentation is a Kadmos vault in docs, materialised at a named commit, and code anchors tie code to notes

## Decision

`docs/` is a Kadmos vault materialised by hand from `abrosimov/kadmos` at
`f37c225` (distribution 0.2.0). Descendant kinds are declared in the
language Kadmos is moving to, `vault.v1` (`.vault-spec.txtpb`), and not in
`cadmus.v1`. Code refers to a note by a code anchor as Kadmos's standard
defines it; a note lists its anchors in `anchored_by` and never carries a
path into code. A refresh re-renders the managed files at a newer commit and
moves the commit recorded in the root `AGENTS.md`.

## Consequences

No installed manifest or receipt: Kadmos ships no materialiser and Lynkeus
was unavailable; validation waits for the tool. Conditional rules of the
form "when X then Y is forbidden" have no `vault.v1` counterpart and are not
declared.

## Evidence

The owner's words of 2026-10-22 (Russian, not transcribed): the template
from `kadmos` at `master` into `docs/`, the plan in Kadmos form, the current
schema language and not the legacy one.
