---
note_id: "20261031150000327"
created: 2026-10-31
language: en
type: note
subtype: requirement
retention: active
aliases:
  - "REQ-00027"
kind: quality
serves:
  - "[[formal-verifier#Otto the modelling agent]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "image-recipe"
authorship: agent
assistant: claude-fable-5-1
---
# REQ-00027 — The image runs without a network

## Need

Agent sandboxes often deny network access, and a run that fetches anything
at run time is neither hermetic nor reproducible.

## Requirement

Hermeticity: every verifier and every manifest-driven command works with the
container's network disabled; nothing is fetched at run time, and no tool
reads configuration from outside the mount and the image.

## Acceptance

- Threshold: the template's full judged run and one call of every verifier
  succeed with `--network none`.
- Measurement: the release pipeline's smoke suite runs with the network
  disabled.

## Anchors

- [[D-014-the-image-entrypoint-is-a-small-go-binary]]
