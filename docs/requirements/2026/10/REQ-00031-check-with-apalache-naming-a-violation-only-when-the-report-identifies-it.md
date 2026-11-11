---
note_id: "20261031180200031"
created: 2026-10-31
language: en
type: note
subtype: requirement
retention: active
aliases:
  - "REQ-00031"
kind: functional
serves:
  - "[[formal-verifier#Mira the model author]]"
status: proposed
supersedes:
  - "[[REQ-00009-check-with-apalache]]"
superseded_by: []
anchored_by: []
authorship: agent
assistant: claude-fable-5-1
---
# REQ-00031 — Check a model with Apalache, naming a violation only when the report identifies it

## Need

apme proves its lifecycle kernel with Apalache in 22 checks, and a contrast
there must fail on the named invariant. Apalache exits 12 for every kind of
counterexample and numbers the violated state invariant instead of naming it,
so a check listing several invariants cannot be judged by name
([[domain-analysis-verifier-behaviour]]). The predecessor's third acceptance
row asked for a name the tool does not report.

## Requirement

The Apalache verifier runs `check` with the `--init`, `--next`, `--cinit`,
`--inv`, `--length` and other options the caller gives; a judged check takes
them from the manifest, reads the class of a counterexample from Apalache's
report, and names the violated invariant only when the check lists exactly
one invariant of that kind; validation refuses a check that expects a
violation and lists more than one.

## Acceptance

| Given | When | Then |
|---|---|---|
| a kernel module with `IndInit`, `Next`, `CInit` and invariant `Inv` | Mira runs a judged check with `init IndInit`, `inv Inv`, `length 1` | it passes when `Inv` is inductive |
| a contrast with `cinit CInitNoBound`, `inv Ranges`, `length 6` | Mira runs it judged | it passes because Apalache reports a state invariant violated, and the record names `Ranges` |
| a contrast expecting `Filled` violated that lists invariants `Ranges` and `Filled` | Mira validates | validation refuses the check, naming rule R7 and the two invariants |
| a holds check listing `Ranges` and `Filled` where `Filled` fails | Mira runs it | `fail`; the record says a state invariant of the two listed was violated, and names none |
| a run that ends in a deadlock while the check expects an invariant violation | Mira runs it | `fail`, with the observed class deadlock |
| the same kernel on `linux/arm64` | Otto runs the check there | the outcome equals the one on `linux/amd64` |

## Anchors

- [[REQ-00009-check-with-apalache]] (predecessor)
- [[INV-00005-an-expected-violation-is-identifiable-from-the-tools-report]]
- [[D-028-the-expected-outcome-vocabulary-read-from-exit-code-and-report]]
- apme `master` `8f3a049`, `internal/tlamodels/apalache/apalache.go`,
  `docs/problem-cards/PC-00011/`.
- `apalache-mc/apalache` main, `ExitCodes.scala`, fetched 2026-10-31.
