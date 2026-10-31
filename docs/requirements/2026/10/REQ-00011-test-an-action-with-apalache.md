---
note_id: "20261031150000311"
created: 2026-10-31
language: en
type: note
subtype: requirement
retention: active
aliases:
  - "REQ-00011"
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
# REQ-00011 — Test one action with Apalache

## Need

A unit test of one action — from any state that satisfies a precondition,
the action leads to a state that satisfies an assertion — pins down an
action's contract without a full model check.

## Requirement

The Apalache verifier runs `test` with the module, the precondition, the
action and the assertion the user names; a judged check takes the three
operator names from the manifest.

## Acceptance

| Given | When | Then |
|---|---|---|
| `Counter.tla` with `PreLocked`, `Release` and `PostUnlocked` | Mira runs Apalache `test Counter.tla PreLocked Release PostUnlocked` | Apalache reports no violation |
| an assertion the action can break | Mira runs the judged check that expects the assertion violated | it passes, and the record names the assertion |

## Anchors

- [[D-004-the-tools-inside]]
- Apalache `test/tla/cli-integration-tests.md` ("test TestGen finds an
  example"), fetched 2026-10-31.
