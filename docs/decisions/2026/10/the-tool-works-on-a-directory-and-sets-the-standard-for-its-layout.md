---
note_id: 20261022211003
created: 2026-10-22
language: en
type: note
subtype: decision
retention: active
aliases:
  - "D-00003"
status: accepted
supersedes: []
superseded_by: []
fpf_patterns: []
---
# D-00003 — The tool works on a directory it is pointed at and sets the standard for its layout and manifest

## Decision

daidalos operates on one directory it is pointed at, by argument or the
current directory, and sets the standard for how that directory is laid out
and described by its manifest. Where a common practice exists for laying out
and running TLA+ projects, the standard adopts it and extends it; it invents
only where no practice exists.

## Consequences

- The tool has no global state about projects: a directory with a manifest is
  a project; without one, the tool can parse and run modules but reports no
  catalogue.
- `tlaplus/Examples` with its per-specification manifest, the TLC `.cfg`
  conventions, Apalache's output directories and the `MC*.tla` naming are the
  practices to adopt first; apme's catalogue and nomos's manifest are the
  practices to extend.
- A repository may hold several model directories; each is a project of its
  own, and nothing above them is standardised.

## Evidence

- The owner's task statement "Prompt: plan a TLA+ toolkit repository", received 2026-10-22, § "What I have decided": the points there are settled; a concern with one is raised in a sentence.
