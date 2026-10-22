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

At the end of this stage the manifest schema exists in protobuf, apme's
catalogue and nomos's four manifests are restated in it by a converter and
validated, and the repository builds, lints and tests under Task. Nothing
runs a TLA+ tool yet. The stage is sized for one session.

## Scope

In:

- `proto/daidalos/<area>/v1/`: the manifest (layout, modules,
  configurations, checks with tool, mode, expected outcome and kind, kept
  evidence policy, code-anchor references, held and active), the pin file,
  the library registry, the run record and the canonical trace, as
  [[the-layout-and-manifest-standard]] and [[counterexamples]] propose
- `buf` lint and breaking configuration; generated Go committed
- the Go module with Kong: `validate`, `fmt`, `convert` (from
  `apme.tlamodels.v1.Catalogue` and `nomos.tla.v1.ModelManifest`), as
  [[the-command-set]] names them
- `Taskfile.yml`, `.hermetic/` bootstrap, `golangci-lint` configuration and
  the repository's own CI, after go-kdl2
- the licence file ([[which-licence-the-repository-carries]])
- fixtures: apme's catalogue at `32563c1`, nomos's manifests at `73ce4f8`,
  the nomos F9 case as a manifest `validate` must refuse

Out:

- any adapter that runs SANY, TLC, PlusCal, Apalache or TLAPS
- the Docker image and GoReleaser

## Deliverable

The schema package, the converter, the validator and the formatter; the
restated apme catalogue and nomos manifests as test fixtures; a passing
repository CI.

## Inputs from the concept

[[the-layout-and-manifest-standard]] (the schema and the origin of every
field); [[the-command-set]] (`validate`, `fmt`, `convert`);
[[every-data-format-is-declared-in-protobuf]]; [[the-tool-is-go-with-kong-and-task]].

## Ordering

Waits on the owner's word alone. Everything waits on it.

## How the result is checked

- `convert` of apme's catalogue yields 179 checks whose id, tool, expected
  outcome, kind, violated property, base chain, constants, timeouts and
  Apalache options equal the originals field for field, shown by a test
  that renders both to the same canonical form.
- `convert` of nomos's manifests yields eighteen lanes with eight checks
  that must be violated, the held and active status and every assurance
  relation carried through.
- `fmt` followed by `validate` round-trips every fixture byte for byte.
- `validate` refuses the F9 fixture and a configuration file the manifest
  does not declare, in both directions.

## What it risks

- The schema fits apme and bends nomos: the relations to specification
  claims become an opaque field. Mitigation: they are carried as typed data
  the tool does not interpret, and nomos's policy over them stays in nomos.
- A field invented where a practice exists. Mitigation: every field names
  its origin in [[the-layout-and-manifest-standard]], and a field with no
  origin needs a sentence of justification.
- One session is not enough. Mitigation: the converter for nomos may slip to
  the next stage; the schema, the apme converter and `validate` may not.

## Entry work

Not yet written. At entry: the decision comparing the schema shapes (one
message with a check list, as apme; one manifest per model with variants,
as nomos; or a model list with checks per model), and the acceptance
criteria above made exact.

## Completion evidence at roadmap level

The four checks above pass in CI; the owner has the word.

## Evidence

- Owner's task statement of 2026-10-22: "The first stage must be small
  enough to finish in one session."
