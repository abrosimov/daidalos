---
note_id: "20261031150000330"
created: 2026-10-31
language: en
type: note
subtype: requirement
retention: buried
aliases:
  - "REQ-00030"
kind: quality
serves:
  - "[[formal-verifier#Petra the outside adopter]]"
status: superseded
supersedes: []
superseded_by:
  - "[[REQ-00034-the-template-checks-in-two-minutes-on-two-cpus]]"
anchored_by: []
authorship: agent
assistant: claude-fable-5-1
---
# REQ-00030 — The template's checks run in two minutes on a two-core runner

## Need

Petra's first impression is the template run; nomos's checklist warns that a
lane longer than a minute on two workers is a model too big to maintain
(`§size`, [[product-specification-research]]).

## Requirement

Usability: the template's validation and full judged run complete within two
minutes of wall time on a two-core hosted runner, once the image is pulled.

## Acceptance

- Threshold: at most 120 seconds for validation plus every template check,
  TLAPS proof included, on GitHub's two-core `ubuntu-latest` runner and on
  its arm64 runner.
- Measurement: the release pipeline times the template run on both platforms
  and fails above the threshold.

## Anchors

- [[REQ-00023-ship-a-template-model-directory]]
