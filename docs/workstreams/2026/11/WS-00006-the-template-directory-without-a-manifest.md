---
note_id: "20261110130000011"
created: 2026-11-10
language: en
type: note
subtype: workstream
retention: active
aliases:
  - "WS-00006"
implements:
  - "[[REQ-00023-ship-a-template-model-directory]]"
  - "[[REQ-00003-check-with-tlc]]"
verifies:
  - "[[SC-00012-tlc-finds-the-template-contrast-violation-in-pass-through]]"
  - "[[SC-00013-the-template-specification-holds-under-tlc-in-pass-through]]"
depends_on:
  - "[[WS-00003-verifier-dispatch-with-the-documented-defaults]]"
agent: "formal-model-writer"
status: planned
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# WS-00006 — The template directory without a manifest

Stage: [[stage-01-the-wrapper]].

## Outcome

The repository holds the template model directory in its first form
([[D-049-the-first-product-is-delivered-in-four-stages-with-spikes-beside-them]]):
in the flat layout, a README, a small PlusCal specification, its TLC
configurations — one under which the invariant holds and one under which
`MutualExclusion` fails — and a proof module, with no manifest, usable
through pass-through only.

## Scope

In:

- the template's modules, configurations and README

Out:

- the manifest ([[WS-00012-the-template-with-its-manifest]]) and an Apalache
  entry module if the spike
  [[WS-00013-spike-apalache-on-a-pluscal-translation]] finds one necessary
- kept counterexamples ([[WS-00019-kept-counterexamples]]) and the copy
  command ([[WS-00011-list-the-checks-and-copy-the-template]])
- a coverage configuration meant for judging
  ([[D-048-a-judged-coverage-check-has-no-exception-list-and-the-configuration-defines-the-scenario]])

## Done when

- [[SC-00012-tlc-finds-the-template-contrast-violation-in-pass-through]] and
  [[SC-00013-the-template-specification-holds-under-tlc-in-pass-through]]
  pass in the image of this stage.
- Every module parses with the SANY verifier.
- The README says what the model is for, what it does not claim, and why it
  uses PlusCal (rules R2 and R18).

## Notes for the executor

- Layout: [[product-specification-model-directory]] and
  [[D-016-the-manifest-lists-paths-and-two-directories-are-reserved]]
  (`proposed`); the illustrative Counter there is the intended size.
- Authoring rules: [[product-specification-model-rules]] (PlusCal rules R14
  to R18), [[D-005-pluscal-is-first-class]].
- Read [[REQ-00023-ship-a-template-model-directory]] with
  [[D-048-a-judged-coverage-check-has-no-exception-list-and-the-configuration-defines-the-scenario]]
  (no coverage check) and
  [[D-049-the-first-product-is-delivered-in-four-stages-with-spikes-beside-them]]
  (two forms of the template).
- Keep it small:
  [[REQ-00034-the-template-checks-in-two-minutes-on-two-cpus]] gives the
  full judged run two minutes on two CPUs, proof included.
