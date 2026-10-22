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

Every format lives under `proto/`. A file people edit is text protobuf laid
out by a formatter; a file a program writes is protobuf JSON in a stable
layout.

## Consequences

- The manifest is a `.proto` before it is a document; examples in the
  concept are illustrations.
- Inputs: apme `proto/apme/tlamodels/v1/`, nomos
  `proto/nomos/tla/v1/model_manifest.proto`, devbox
  `proto/apalache/itf/v1/itf.proto`.
- `buf` lint and breaking checks guard the schemas; a round trip reproduces
  a file byte for byte, as nomos checks.

## Evidence

The owner's task statement of 2026-10-22, § "What I have decided".
