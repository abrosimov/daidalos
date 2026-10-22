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
reference_scheme: "a release tag; for a running instance, the image digest or package checksum plus its pin file"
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

**Referent.** The command-line program that reads a model directory, drives
the TLA+ tools and writes run records; the image and packages carrying it.

**Claim scope.** What it reads, runs, writes, reports and refuses. Not the
correctness of any model.

Claims: [[tla-toolkit]], [[the-command-set]], [[distribution-and-pinning]];
card [[three-runners-of-one-discipline-drift-apart]].
