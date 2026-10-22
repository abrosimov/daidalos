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
  - "C.22.2"
  - "NOT.1"
---
# Stage 01 — The standard and its schema

## Objective

The manifest schema exists in protobuf; apme's catalogue and nomos's four
manifests are restated in it by a converter and validated; the repository
builds, lints and tests under Task. No TLA+ tool runs yet. One session.

## Scope

In: `proto/daidalos/*/v1/` (manifest, pins, registry, run record, canonical
trace); `buf`; the Go module with `validate`, `fmt`, `convert apme`,
`convert nomos`; `Taskfile.yml`, `.hermetic/`, `golangci-lint`, repository
CI after go-kdl2; the licence file; fixtures (apme catalogue at `32563c1`,
nomos manifests at `73ce4f8`, nomos's F9 case as a manifest `validate` must
refuse). Out: any tool adapter; image and GoReleaser.

## Deliverable

Schemas, converter, validator, formatter, fixtures, green CI.

## Inputs

[[layout-and-manifest]], [[the-command-set]],
[[every-data-format-is-declared-in-protobuf]], [[the-tool-is-go-with-kong-and-task]].

## Checked by

- `convert apme` yields 179 checks equal to the originals field for field,
  shown by rendering both to one canonical form.
- `convert nomos` yields 18 lanes, eight must-violate checks, status and
  relations carried through.
- `fmt` then `validate` round-trips every fixture byte for byte.
- `validate` refuses the F9 fixture and an undeclared configuration file.

## Risks

The schema fits apme and bends nomos (relations become opaque): they are
carried as typed data, and nomos's policy stays in nomos. A field invented
where practice exists: every field names its origin. One session is short:
the nomos converter may slip to stage 02; schema, apme converter and
`validate` may not.

## Decision at entry

The schema shape: one check list per directory (apme), one manifest per
model with variants (nomos), or models with checks inside.

## Entry work

Not yet written.
