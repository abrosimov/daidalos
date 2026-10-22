---
note_id: 20261022211002
created: 2026-10-22
language: en
type: note
subtype: decision
retention: active
aliases:
  - "D-00002"
status: accepted
supersedes: []
superseded_by: []
fpf_patterns: []
---
# D-00002 — Every data format the tool reads or writes is declared in protobuf

## Decision

Every data format daidalos reads or writes is declared in protobuf under
`proto/`. A file people edit (a manifest, a pin file, a registry of libraries)
is text protobuf, laid out by a formatter so that two authors produce the same
bytes. A file a program writes (a run record, a report, a canonical trace) is
protobuf JSON in a stable layout. No format is implied by Go structs alone; no
YAML, TOML or ad-hoc JSON.

## Consequences

- The manifest schema the plan proposes is a `.proto` file before it is a
  document; the examples in the concept notes are illustrations of it.
- apme's `proto/apme/tlamodels/v1/` and nomos's
  `proto/nomos/tla/v1/model_manifest.proto` are the two inputs the schema is
  derived from; the devbox ITF contract `proto/apalache/itf/v1/itf.proto` is
  the third.
- `buf` lint and breaking checks guard the schemas; a breaking change to a
  published schema is a new package version.
- The canonical text form is what nomos already checks: a round trip through
  the schema must reproduce the file byte for byte.

## Evidence

- The owner's task statement "Prompt: plan a TLA+ toolkit repository", received 2026-10-22, § "What I have decided": the points there are settled; a concern with one is raised in a sentence.
