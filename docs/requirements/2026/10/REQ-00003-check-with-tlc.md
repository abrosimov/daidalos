---
note_id: "20261031150000303"
created: 2026-10-31
language: en
type: note
subtype: requirement
retention: active
aliases:
  - "REQ-00003"
kind: functional
serves:
  - "[[formal-verifier#Mira the model author]]"
  - "[[formal-verifier#Petra the outside adopter]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by: []
authorship: agent
assistant: claude-fable-5-1
---
# REQ-00003 — Check a model exhaustively with TLC

## Need

Exhaustive model checking with TLC is the core check of every model the owner
keeps: apme runs 157 TLC checks, nomos every variant
([[product-specification-research]]).

## Requirement

The TLC verifier runs an exhaustive check of a named module under a named
configuration, with Community Modules' Java overrides on the classpath, TLC's
state files written under the model's scratch directory, and every TLC
option the user passes honoured.

## Acceptance

| Given | When | Then |
|---|---|---|
| `Counter.tla` and `Counter.cfg` whose invariant holds | Mira runs the TLC verifier with `-config Counter.cfg Counter.tla` | TLC reports no error and the state counts; the exit status is TLC's success |
| `Counter_nolock.cfg`, under which `MutualExclusion` fails | Mira runs it with that configuration | TLC prints the counterexample and the violated invariant's name; the exit status is TLC's for a safety violation |
| a module using `SequencesExt` operators with Java overrides | Mira runs TLC on it | the overrides are used (TLC does not warn that they are missing) |
| a run that finishes | Mira lists the model directory afterwards | no `states/` directory appears outside `.build/` |

## Anchors

- [[D-004-the-tools-inside]]
- [[REQ-00015-write-only-inside-the-model-directory-as-the-caller]]
