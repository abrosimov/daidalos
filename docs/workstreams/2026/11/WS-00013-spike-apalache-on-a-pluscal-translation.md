---
note_id: "20261110130000018"
created: 2026-11-10
language: en
type: note
subtype: workstream
retention: active
aliases:
  - "WS-00013"
implements:
  - "[[REQ-00008-typecheck-with-apalache]]"
  - "[[REQ-00023-ship-a-template-model-directory]]"
verifies:
  - "[[SC-00028-apalache-typechecks-the-template-pluscal-translation]]"
  - "[[INV-00019-a-committed-pluscal-translation-regenerates-unchanged]]"
depends_on:
  - "[[WS-00006-the-template-directory-without-a-manifest]]"
agent: "formal-model-writer"
status: planned
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# WS-00013 — Spike: Apalache on a PlusCal translation

Stage: [[stage-02-the-standard]].

## Outcome

A recorded result for risk R5 of [[domain-analysis]] and its open challenge
5: whether the pinned Apalache typechecks the template's PlusCal
translation, with which annotations, and whether they survive retranslation
— or that the template's Apalache checks need a separate entry module.

## Scope

In:

- experiments on the template module in the image of
  [[stage-01-the-wrapper]]

Out:

- changing the template ([[WS-00012-the-template-with-its-manifest]] applies
  the result)

## Done when

- [[SC-00028-apalache-typechecks-the-template-pluscal-translation]] has been
  run; its outcome, pass or fail, is the result.
- The commands, the pinned versions and the outputs are recorded and cited
  in the entry work of [[stage-02-the-standard]].

## Notes for the executor

- Constraint: section "Constraints" of [[domain-analysis]] (Apalache on
  PlusCal translations).
- Translation rules R15 and R16: [[product-specification-model-rules]].
