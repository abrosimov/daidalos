---
note_id: "20261031150000307"
created: 2026-10-31
language: en
type: note
subtype: requirement
retention: buried
aliases:
  - "REQ-00007"
kind: functional
serves:
  - "[[formal-verifier#Mira the model author]]"
status: superseded
supersedes: []
superseded_by:
  - "[[REQ-00037-translate-pluscal-without-touching-other-files-and-detect-stale-translations]]"
anchored_by: []
authorship: agent
assistant: claude-fable-5-1
---
# REQ-00007 — Translate PlusCal, and detect a stale translation

## Need

A PlusCal module whose committed translation lags its algorithm is checked
against the wrong specification; nomos guards it with a shell script and
`perl` ([[product-specification-research]]).

## Requirement

The PlusCal verifier translates a module in place; a judged translation
check translates a copy and passes only when the result, after one fixed
whitespace normalisation, equals the committed module byte for byte, showing
the difference otherwise.

## Acceptance

| Given | When | Then |
|---|---|---|
| `Counter.tla` whose committed translation is current | Mira runs the judged translation check | it passes and the file is unchanged |
| `Counter.tla` whose algorithm gained a label after the last translation | Mira runs the judged translation check | it fails, shows the difference, and leaves the committed file unchanged |
| the same stale module | Mira runs the PlusCal verifier pass-through | the module is retranslated in place, with the same normalisation, so a following judged check passes |
| a module with no algorithm declared `pluscal` in the manifest | Mira validates the directory | validation fails on rule R14 |

## Anchors

- [[D-005-pluscal-is-first-class]]
- Rules R14 and R15 of [[product-specification-model-rules]]
