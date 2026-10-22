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

The documentation of daidalos is a Kadmos vault in `docs/`, as in apme. It is
materialised by hand from the distribution manifest of `abrosimov/kadmos` at
commit `f37c225` (distribution version 0.2.0), with the descendant kinds apme
declared (concept, decision, open question, problem card, entity of concern,
roadmap, research tool) declared again here in both schema languages Kadmos
currently states. A file outside the vault refers to a note by a code anchor
as Kadmos's code-anchors standard defines it; a note lists the slugs that
name it in `anchored_by` and never carries a path into code. A refresh
re-renders the managed files from the manifest at a newer commit and moves
the commit recorded in the root `AGENTS.md`.

## Consequences

- The installed manifest and the distribution receipt were not written:
  Kadmos ships no materialiser and Lynkeus was not available. Validation
  waits for the tool.
- The plan is the first phase of this vault: a concept package, its
  decisions, its open questions, its problem cards and its roadmap.
- The prompt's open question whether the documentation is a Kadmos vault is
  answered by this decision.

## Evidence

- The owner's words of 2026-10-22 (Russian, not transcribed): the
  documentation template is taken from `abrosimov/kadmos` at `master` and
  placed in `docs/`; the plan is written in Kadmos form; daidalos is the place
  of the tool and the plan is its first phase.
- `abrosimov/kadmos` at `f37c225`: `distribution/manifest.json`,
  `standards/code-anchors.md`, `standards/cross-instance-references.md`, read
  2026-10-22.
- `abrosimov/apme` at `32563c1`: `docs/PROJECT_AGENTS.md` and the
  per-directory `.vault-schema.txtpb` files, read 2026-10-22.
