---
note_id: "20261031150000309"
created: 2026-10-31
language: en
type: note
subtype: requirement
retention: buried
aliases:
  - "REQ-00009"
kind: functional
serves:
  - "[[formal-verifier#Mira the model author]]"
status: superseded
supersedes: []
superseded_by:
  - "[[REQ-00031-check-with-apalache-naming-a-violation-only-when-the-report-identifies-it]]"
anchored_by: []
authorship: agent
assistant: claude-fable-5-1
---
# REQ-00009 — Check a model symbolically with Apalache, bounded or inductive

## Need

apme proves its lifecycle kernel's generation rules with Apalache as an
inductive invariant over symbolic bounds, in 22 checks
([[product-specification-research]]).

## Requirement

The Apalache verifier runs `check` with the `--init`, `--next`, `--cinit`,
`--inv` (one or several), `--length` and other options the user gives; a
judged check takes them from the manifest and judges the outcome, naming the
violated invariant when there is one.

## Acceptance

| Given | When | Then |
|---|---|---|
| a kernel module with `IndInit`, `Next`, `CInit` and invariant `Inv` | Mira runs a judged check with `init IndInit`, `inv Inv`, `length 1` | it passes when `Inv` is inductive |
| a contrast with `cinit CInitNoBound` and `inv Ranges`, `length 6` | Mira runs it judged | it passes because Apalache reports `Ranges` violated, and the record names `Ranges` |
| a judged check listing invariants `Ranges` and `Filled` where only `Filled` fails | Mira runs it | the record names `Filled` as the violated one |
| the same kernel on `linux/arm64` | Otto runs the check there | the outcome equals the one on `linux/amd64` |

## Anchors

- [[D-004-the-tools-inside]]
- [[REQ-00024-two-platforms-with-identical-tools]]
