---
note_id: "20261031150000318"
created: 2026-10-31
language: en
type: note
subtype: requirement
retention: active
aliases:
  - "REQ-00018"
kind: functional
serves:
  - "[[formal-verifier#Otto the modelling agent]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "check-listing-schema"
  - "select-checks-by-id-pattern"
  - "list-the-declared-checks"
authorship: agent
assistant: claude-fable-5-1
---
# REQ-00018 — List the checks a manifest declares

## Need

Before running anything, Otto must know what a model claims and what each
check must report; apme's `tlam list` serves that purpose
([[product-specification-research]]).

## Requirement

A command lists every declared check with its id, tool, mode, expected
outcome, violated property, kind and claim, in manifest order; it accepts
the same id patterns as the check command; it can emit protobuf JSON.

## Acceptance

| Given | When | Then |
|---|---|---|
| the template directory with three checks | Otto lists them | three lines, each with id, tool, mode, expected outcome and claim |
| the pattern `counter.mutex*` | Otto lists | only the two checks whose ids start with `counter.mutex` |
| the machine-readable flag | Otto lists | the same content as protobuf JSON |

## Anchors

- [[D-015-one-text-protobuf-manifest-per-model-directory]]
