---
note_id: "20261031150000305"
created: 2026-10-31
language: en
type: note
subtype: requirement
retention: active
aliases:
  - "REQ-00005"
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
# REQ-00005 — Report action coverage with TLC, and judge dead actions

## Need

An action that is never taken makes every property that depends on it
vacuous; the owner wants coverage to find dead actions
([[D-007-ci-runs-a-cheap-tier-per-pull-request-and-a-full-tier-weekly]]).

## Requirement

The TLC verifier runs with `-coverage`; a judged coverage check passes only
when every action of the specification is taken at least once, and names
every action that is not.

## Acceptance

| Given | When | Then |
|---|---|---|
| `Counter.tla` whose four actions are all reachable | Mira runs the judged coverage check | it passes and the record lists each action with its count |
| a specification whose action `Reset` is never enabled | Mira runs the judged coverage check | it fails and names `Reset` as never taken |
| the same specification | Petra runs TLC pass-through with `-coverage 1` | TLC's own coverage report appears, unjudged |

## Anchors

- [[D-004-the-tools-inside]]
- Appetite cut order 2 in [[formal-verifier]]: the judged form may be cut,
  the pass-through may not.
