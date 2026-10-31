---
note_id: "20261031150000324"
created: 2026-10-31
language: en
type: note
subtype: requirement
retention: active
aliases:
  - "REQ-00024"
kind: quality
serves:
  - "[[formal-verifier#Otto the modelling agent]]"
  - "[[formal-verifier#Mira the model author]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by: []
authorship: agent
assistant: claude-fable-5-1
---
# REQ-00024 — Two platforms with identical tools

## Need

The owner works on arm64 machines and CI runs on amd64; a verdict must not
depend on which one produced it
([[D-009-one-full-public-docker-image-for-amd64-and-arm64]]).

## Requirement

Portability: every release is one multi-platform image for `linux/amd64` and
`linux/arm64`, both natively runnable, carrying the same versions of every
tool and library; for TLAPS on arm64, "the same" means the same tlapm source
and back-end versions ([[D-025-tlaps-for-arm64-is-built-from-source]]).

## Acceptance

- Threshold: on both platforms, the template's judged run produces records
  that are identical except for the platform field, and the tools report
  lists the same versions.
- Measurement: the release pipeline runs the template and one call of every
  verifier on each platform's image before publishing; a difference blocks
  the release.
- Exception, only if the owner chooses it:
  [[OQ-003-what-the-arm64-image-ships-if-tlaps-cannot-be-built-for-it]].

## Anchors

- [[D-009-one-full-public-docker-image-for-amd64-and-arm64]]
