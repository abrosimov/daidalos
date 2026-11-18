---
note_id: "20261031150000322"
created: 2026-10-31
language: en
type: note
subtype: requirement
retention: active
aliases:
  - "REQ-00022"
kind: functional
serves:
  - "[[formal-verifier#Mira the model author]]"
  - "[[formal-verifier#Otto the modelling agent]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "listing-carries-the-model-status"
  - "record-carries-the-model-status"
authorship: agent
assistant: claude-fable-5-1
---
# REQ-00022 — Report a model's held or active status with its results

## Need

A held model is a candidate; a reader who sees its `pass` without its status
takes it for evidence of an accepted contract — the confusion nomos's
manifest rules exist to prevent ([[product-specification-research]]).

## Requirement

Every list, every judged result and every record of a run shows the model's
status; validation refuses an `evidences` anchor in a held model's manifest.

## Acceptance

| Given | When | Then |
|---|---|---|
| a held model whose checks all pass | Otto runs them | each result reads as passed for a held model, and the summary says the model is held |
| a held model whose manifest has an `evidences` anchor above a check | Mira validates | it reports R31 for that anchor |
| an active model | Otto lists its checks | the listing names the model as active |

## Anchors

- [[D-019-held-and-active-are-declared-per-model]]
