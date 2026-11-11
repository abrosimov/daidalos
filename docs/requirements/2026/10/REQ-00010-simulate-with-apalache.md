---
note_id: "20261031150000310"
created: 2026-10-31
language: en
type: note
subtype: requirement
retention: active
aliases:
  - "REQ-00010"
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
# REQ-00010 — Simulate a model symbolically with Apalache

## Need

Apalache's random symbolic runs explore long behaviours at a fraction of a
bounded check's cost, which serves the owner's aim of saving cost through
simulation ([[D-007-ci-runs-a-cheap-tier-per-pull-request-and-a-full-tier-weekly]]).

## Requirement

The Apalache verifier runs `simulate` with `--max-run`, `--length` and the
other checker options; a judged check takes them from the manifest.

## Acceptance

| Given | When | Then |
|---|---|---|
| `Counter.tla` annotated for Apalache | Mira runs Apalache `simulate --max-run=20 --length=10 --inv=MutualExclusion Counter.tla` | Apalache reports 20 runs and no violation |
| a configuration under which `MutualExclusion` fails | Mira runs the same | Apalache reports the violation and writes its counterexample under `.build/` |

## Anchors

- [[D-004-the-tools-inside]]
