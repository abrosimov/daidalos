---
note_id: "20261031150000319"
created: 2026-10-31
language: en
type: note
subtype: requirement
retention: active
aliases:
  - "REQ-00019"
kind: functional
serves:
  - "[[formal-verifier#Mira the model author]]"
  - "[[formal-verifier#Otto the modelling agent]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "vector-schema"
  - "judge-declared-checks"
authorship: agent
assistant: claude-fable-5-1
---
# REQ-00019 — Run declared checks and judge each against its expected outcome

## Need

The owner's discipline — a check that must be violated and is not is a
deviation, never a pass — holds only where a runner enforces it
([[D-008-every-check-declares-its-expected-outcome]]). Today only apme's
runner does.

## Requirement

A command runs the checks whose ids match the given patterns (all when
`'*'`), each with its declared tool, mode, module, configuration and
options, and reports per check `pass`, `fail` or `inconclusive` under rule
R9 of [[product-specification-model-rules]]; the command fails when any
check is not `pass`. TLC checks run with the declared workers (one by
default) and a fixed fingerprint.

## Acceptance

| Given | When | Then |
|---|---|---|
| `counter.mutex` expects holds and the invariant holds | Mira runs it | `pass` |
| `counter.mutex.no-lock` expects `MutualExclusion` violated, and TLC violates it | Mira runs it | `pass`, with `MutualExclusion` named as observed |
| the same contrast, after a change that makes the lock unconditional | Mira runs it | `fail`, reported as "expected a violation of MutualExclusion; none occurred" |
| a contrast expecting `MutualExclusion` while TLC violates `TypeOK` | Mira runs it | `fail`, naming both properties |
| a check that exceeds its 900-second timeout | Mira runs it | `inconclusive`, and the command fails |
| a held model's checks | Mira runs them | they run and are judged exactly as an active model's |

## Anchors

- [[D-018-the-expected-outcome-vocabulary]]
- [[D-014-the-image-entrypoint-is-a-small-go-binary]]
- Appetite cut order 1 in [[formal-verifier]]: TLAPS checks may stay
  pass-through.
