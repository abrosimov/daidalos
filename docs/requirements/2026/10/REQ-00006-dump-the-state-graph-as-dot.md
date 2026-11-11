---
note_id: "20261031150000306"
created: 2026-10-31
language: en
type: note
subtype: requirement
retention: active
aliases:
  - "REQ-00006"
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
# REQ-00006 — Write a model's state graph as a `dot` file

## Need

A drawn state graph explains a small model to a reader faster than prose,
and the owner wants releases to publish them
([[D-007-ci-runs-a-cheap-tier-per-pull-request-and-a-full-tier-weekly]]).

## Requirement

The TLC verifier writes the state graph with `-dump dot` and the options the
user gives; a judged check that asks for its graph writes it under `.build/`,
named after the check.

## Acceptance

| Given | When | Then |
|---|---|---|
| `Counter.tla` with 12 reachable states | Mira runs TLC with `-dump dot,actionlabels .build/counter.dot` | `.build/counter.dot` exists, owned by her, with 12 nodes |
| a check `counter.mutex` that asks for its graph | Mira runs it judged | `.build/counter.mutex.dot` exists after the run, whatever the outcome |

## Anchors

- [[D-004-the-tools-inside]]
- `dump_dot` in [[product-specification-model-directory]]
