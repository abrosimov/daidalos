---
note_id: "20261031150000313"
created: 2026-10-31
language: en
type: note
subtype: requirement
retention: active
aliases:
  - "REQ-00013"
kind: functional
serves:
  - "[[formal-verifier#Otto the modelling agent]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "tools-report-schema"
  - "tools-report"
authorship: agent
assistant: claude-fable-5-1
---
# REQ-00013 — Report the tools inside the image

## Need

Otto must cite which tool and which build produced a verdict; apme records
each tool's banner in every package and results record
([[product-specification-research]]).

## Requirement

A command of the image reports every pinned tool and library: name,
version, the sha256 it was verified against, the banner it prints, the
image's own version and the platform.

## Acceptance

| Given | When | Then |
|---|---|---|
| the image of version `0.1.0` on `linux/amd64` | Otto asks it for its tools | each of tla2tools, Apalache, tlapm with its back ends, Community Modules and the JDK is listed with version and sha256, and the image version and platform are named |
| the same request with a machine-readable flag | Otto asks it | the same content comes as protobuf JSON |
| the arm64 image of the same version | Otto asks it | the same versions are listed; any artefact built on arm64 shows its own sha256 |

## Anchors

- [[D-023-tools-are-pinned-in-one-file-and-mirrored]]
- [[D-002-every-format-is-declared-in-protobuf]]
