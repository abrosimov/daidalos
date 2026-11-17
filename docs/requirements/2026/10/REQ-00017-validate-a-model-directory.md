---
note_id: "20261031150000317"
created: 2026-10-31
language: en
type: note
subtype: requirement
retention: active
aliases:
  - "REQ-00017"
kind: functional
serves:
  - "[[formal-verifier#Mira the model author]]"
  - "[[formal-verifier#Otto the modelling agent]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "validate-a-model-directory"
  - "three-findings-in-one-run"
authorship: agent
assistant: claude-fable-5-1
---
# REQ-00017 — Validate a model directory against the manifest schema and the rules

## Need

nomos's traps — a property no configuration names, a configuration nobody
declared, a translation nobody refreshed — are silent until a false record
is written ([[product-specification-research]]). Mira and Otto need them
caught before any check runs.

## Requirement

A command of the image validates the working directory: the manifest against
its schema, every rule marked **checked** in
[[product-specification-model-rules]] that needs no model run, and the parse
of every module; it reports every violation with the rule's id and the file
and field concerned, not only the first.

## Acceptance

| Given | When | Then |
|---|---|---|
| the template directory, unchanged | Mira validates it | it reports no finding and exits with success |
| a manifest with an unknown key `expected` | Mira validates | it reports the key and its line, and exits with the invalid-manifest code |
| a check `counter.mutex.no-lock` expecting a violation with no `violates` | Mira validates | it reports R7 for that check |
| `Counter_extra.cfg` on disk that no check names | Mira validates | it reports R3 for that file |
| a model with a contrast and no `counterexamples` policy | Mira validates | it reports R23 |
| three findings at once | Mira validates | all three are reported in one run |

## Anchors

- [[D-015-one-text-protobuf-manifest-per-model-directory]]
- [[D-008-every-check-declares-its-expected-outcome]]
