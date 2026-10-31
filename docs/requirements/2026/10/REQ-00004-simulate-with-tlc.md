---
note_id: "20261031150000304"
created: 2026-10-31
language: en
type: note
subtype: requirement
retention: active
aliases:
  - "REQ-00004"
kind: functional
serves:
  - "[[formal-verifier#Mira the model author]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by: []
authorship: agent
assistant: claude-fable-5-1
---
# REQ-00004 — Simulate a model with TLC

## Need

Simulation is how the owner means to save cost and find defects in models
too large to exhaust; the later cheap CI tier runs it on every pull request
([[D-007-ci-runs-a-cheap-tier-per-pull-request-and-a-full-tier-weekly]]).

## Requirement

The TLC verifier runs `-simulate` with the number of traces, the depth and
the seed the user gives; a judged simulation check takes them from the
manifest.

## Acceptance

| Given | When | Then |
|---|---|---|
| `Counter.tla` with `Counter.cfg` | Mira runs TLC with `-simulate num=100 -depth 50 -seed 7` | TLC generates up to 100 traces of depth 50 and reports no violation |
| the same arguments run twice | Mira compares both outputs | the traces explored are the same, because the seed is fixed |
| a configuration under which an invariant fails within depth 10 | Mira simulates with depth 50 | TLC reports the violation and its trace |

## Anchors

- [[D-004-the-tools-inside]]
- Rule R13 of [[product-specification-model-rules]]
