---
note_id: "20261031150000325"
created: 2026-10-31
language: en
type: note
subtype: requirement
retention: active
aliases:
  - "REQ-00025"
kind: quality
serves:
  - "[[formal-verifier#Otto the modelling agent]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "pins-schema"
  - "first-pins"
  - "artefact-verification"
authorship: agent
assistant: claude-fable-5-1
---
# REQ-00025 — Every external artefact is pinned and verified by sha256

## Need

Two upstream sources replace assets under a fixed name; an unverified
download can change a verdict without anyone changing anything
([[D-023-tools-are-pinned-in-one-file-and-mirrored]]).

## Requirement

Integrity: every artefact the image contains that does not come from this
repository's source — tool archives, jars, back ends, the JDK — is named in
the pins file with its sha256, verified at build on every platform, and
refused on mismatch.

## Acceptance

- Threshold: zero unpinned external artefacts; a build with one wrong digest
  fails before any image is produced.
- Measurement: a release build with a deliberately altered digest in a copy
  of the pins file fails; the tools report of the published image lists a
  sha256 for every entry.

## Anchors

- [[D-023-tools-are-pinned-in-one-file-and-mirrored]]
- [[D-024-the-first-tool-pins]]
