---
note_id: "20261031150000308"
created: 2026-10-31
language: en
type: note
subtype: requirement
retention: active
aliases:
  - "REQ-00008"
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
# REQ-00008 — Typecheck a module with Apalache

## Need

Apalache's type checker catches a class of mistakes cheaply and is the first
step of every symbolic check; the later cheap CI tier runs it per pull
request ([[D-007-ci-runs-a-cheap-tier-per-pull-request-and-a-full-tier-weekly]]).

## Requirement

The Apalache verifier runs `typecheck` on a named module, reading no
configuration file the user did not name, and writing its output under the
model's scratch directory.

## Acceptance

| Given | When | Then |
|---|---|---|
| `Counter.tla` with type annotations on every constant and variable | Mira runs Apalache `typecheck Counter.tla` | it reports the module typechecks; exit status success |
| a variable without an annotation | Mira runs the same | Apalache reports the missing type; exit status is Apalache's error status |
| a stray `.apalache.json` in the working directory setting `--length=1` | Mira runs a judged Apalache check | the stray file has no effect on the run |
| any run | Mira lists the directory afterwards | `_apalache-out/` appears nowhere outside `.build/` |

## Anchors

- [[D-004-the-tools-inside]]
- Rabbit hole "configuration leaking in" in [[formal-verifier]]
