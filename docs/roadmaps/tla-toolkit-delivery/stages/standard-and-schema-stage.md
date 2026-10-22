---
note_id: 20261022216101
created: 2026-10-22
language: en
type: note
subtype: roadmap-item
retention: active
status: planned
priority: high
roadmap: "[[plan]]"
stage_order: 1
depends_on: []
fpf_patterns:
  - "NOT.1"
---
# Stage 01 — The standard and its schema

## Objective

The manifest schema exists in protobuf; the first adopters' catalogues are
imported into it and validate; the repository builds, lints and tests under
Task. No TLA+ tool runs yet. One session.

## Scope

In: `proto/daidalos/*/v1/` (manifest, pins, registry, run record, canonical
trace); `buf`; the Go module with `validate`, `fmt`, `import`;
`Taskfile.yml`, `.hermetic/`, lint, repository CI; the licence file;
fixtures: the two adopters' catalogues at named commits and one manifest
`validate` must refuse (a property declared and run by no configuration).
Out: tool adapters; image and GoReleaser.

## Inputs

[[layout-and-manifest]], [[the-command-set]].

## Checked by

- `import` of each adopter's catalogue is equal to the original field for
  field, shown by rendering both to one canonical form (179 checks; 18
  lanes with eight must-violate checks).
- `fmt` then `validate` round-trips every fixture byte for byte.
- `validate` refuses the bad fixture and an undeclared configuration file.

## Risks

A field invented where practice exists: every field's origin is in
[[four-practices-compared]]. One session is short: the second importer may
slip to stage 02; schema, first importer and `validate` may not.

## Decision at entry

Which relations between bodies the manifest declares beyond what SANY
reads from `EXTENDS` and `INSTANCE`: `refines`, `probes`, `supersedes` as
proposed, or fewer.

## Entry work

Not yet written.
