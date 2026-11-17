---
note_id: "20261031150000323"
created: 2026-10-31
language: en
type: note
subtype: requirement
retention: active
aliases:
  - "REQ-00023"
kind: functional
serves:
  - "[[formal-verifier#Petra the outside adopter]]"
  - "[[formal-verifier#Mira the model author]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "copy-the-template"
  - "template-refuses-an-occupied-target"
  - "template-validates-and-every-check-passes"
authorship: agent
assistant: claude-fable-5-1
---
# REQ-00023 — Ship a template model directory that validates and passes

## Need

Petra learns the standard fastest from a working example; nomos's skeleton
carries placeholders that fail on purpose, which teaches the traps but not
a working whole ([[product-specification-research]]).

## Requirement

The repository ships one template model directory in the layout of
[[product-specification-model-directory]]: a README, a small PlusCal
specification, a manifest, and at least one check of every judged mode the
first product supports — parse, translation current, TLC exhaustive, TLC
simulate, TLC coverage, Apalache typecheck, Apalache check, Apalache test,
TLAPS proof — including one contrast and one witness. It validates, and every
check passes, in the image of the same release; the image can copy it into a
new directory.

## Acceptance

| Given | When | Then |
|---|---|---|
| an empty directory | Petra asks the image for the template | the template's files appear in her directory, owned by her |
| the copied template | Petra validates it and runs every check | no finding, every check `pass` |
| the copied template with the lock removed from the algorithm | Petra retranslates and runs every check | the contrast still passes, `counter.mutex` fails, and the record says so |

## Anchors

- [[D-013-the-first-product-is-the-image-the-template-and-the-rules]]
- [[REQ-00030-the-template-checks-in-two-minutes]]
