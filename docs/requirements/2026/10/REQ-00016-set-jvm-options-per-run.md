---
note_id: "20261031150000316"
created: 2026-10-31
language: en
type: note
subtype: requirement
retention: active
aliases:
  - "REQ-00016"
kind: functional
serves:
  - "[[formal-verifier#Mira the model author]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "jvm-options-variable"
authorship: agent
assistant: claude-fable-5-1
---
# REQ-00016 — Set JVM options per run

## Need

Large models need more heap than a default JVM gives; apme sets `heap` per
check and Apalache reads `JVM_ARGS` ([[product-specification-research]]).

## Requirement

A run may set the JVM heap and options through one documented environment
variable that every Java tool in the image honours; a judged check uses the
manifest's `heap` and lets the variable add options but not override it.

## Acceptance

| Given | When | Then |
|---|---|---|
| a TLC run | Mira passes the variable with `-Xmx4g` | TLC runs with a 4 GB maximum heap |
| an Apalache run | Mira passes the same variable | Apalache runs with a 4 GB maximum heap |
| a judged check with `heap: "8g"` | Mira passes the variable with `-Xmx4g` | the check runs with 8 GB and the record names 8 GB |

## Anchors

- Apalache `docs/src/apalache/running.md` §1.3, fetched 2026-10-31.
