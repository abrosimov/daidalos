---
note_id: 20261022212001
created: 2026-10-22
language: en
type: note
subtype: entity-of-concern
retention: active
aliases:
  - "EOC-00001"
nature: system
reference_scheme: "the Go module and its released artefacts: a CLI version tag, an image digest"
status: active
concerned_in:
  - "[[tla-toolkit]]"
  - "[[the-command-set]]"
  - "[[three-runners-of-one-discipline-drift-apart]]"
  - "[[distribution-and-pinning]]"
authorship: agent
assistant: claude
---
# The daidalos tool

**Referent.** The acting system this repository builds: one command-line
program that reads a model directory, drives the TLA+ tools and writes run
records; and the Docker image and packages that carry it.

**Reference scheme.** A released version tag of the Go module; for a running
instance, the image digest or the package checksum plus the pin file it
carries.

**Claim scope.** Claims about what the tool reads, runs and writes, what it
reports, and what it refuses. Not claims about the correctness of any model it
runs, which belong to the model's own repository.

## Claims about it live in

- [[tla-toolkit]], [[the-command-set]], [[distribution-and-pinning]].
- Card: [[three-runners-of-one-discipline-drift-apart]].
