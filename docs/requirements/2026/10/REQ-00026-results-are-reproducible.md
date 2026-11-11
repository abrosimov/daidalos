---
note_id: "20261031150000326"
created: 2026-10-31
language: en
type: note
subtype: requirement
retention: active
aliases:
  - "REQ-00026"
kind: quality
serves:
  - "[[formal-verifier#Otto the modelling agent]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by: []
authorship: agent
assistant: claude-fable-5-1
---
# REQ-00026 — Results are reproducible from an image version and a commit

## Need

Otto's verdict is worth citing only if an owner can rerun it and get the
same answer ([[formal-verifier#Otto the modelling agent]]).

## Requirement

Reproducibility: a published version tag always names the same image
digest, and a judged run of the same model directory with the same image
gives the same record of the run.

## Acceptance

- Threshold: two judged runs of the template, on two different machines of
  the same platform, give byte-identical records; a version tag's digest
  never changes after publication.
- Measurement: the release pipeline runs the template twice and compares the
  records; the registry's history of each tag shows one digest.

## Anchors

- [[D-026-the-image-is-published-to-ghcr-with-immutable-version-tags]]
- [[REQ-00020-write-the-record-of-a-run]]
