---
note_id: "20261110130000027"
created: 2026-11-10
language: en
type: note
subtype: workstream
retention: active
aliases:
  - "WS-00022"
implements:
  - "[[REQ-00024-two-platforms-with-identical-tools]]"
  - "[[REQ-00012-check-proofs-with-tlaps]]"
verifies:
  - "[[SC-00041-the-fork-builds-z3-4-8-9-for-linux-arm64]]"
  - "[[INV-00010-both-platforms-carry-the-same-tool-and-back-end-versions]]"
depends_on: []
agent: "software-engineer-go"
status: in-progress
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# WS-00022 — Spike: Z3 4.8.9 on aarch64

Stage: [[stage-04-the-release]].

## Outcome

A recorded result for risk R1 of [[domain-analysis]]: the first run, on
`ubuntu-24.04-arm`, of the release workflow of the owner's fork of
`tlaplus/tlapm` carrying the three changes of
[[D-043-tlaps-for-linux-arm64-is-built-from-a-fork-of-tlapm-and-the-changes-go-upstream]],
with the fork commit, the run's address, its outcome and its log.

## Scope

In:

- in the owner's fork, not in this repository: the aarch64 case of
  `deps/isabelle/dune.mk`, the arm64 case of `deps/z3/Makefile`, the arm64
  entry of the release workflow's matrix

Out:

- the pull request upstream and the pin change
  ([[WS-00023-tlaps-for-linux-arm64-from-the-fork]])
- this repository's image build

## Done when

- [[SC-00041-the-fork-builds-z3-4-8-9-for-linux-arm64]] has been run; its
  outcome is the result.
- The run's log is cited in the entry work of [[stage-04-the-release]].

## Notes for the executor

-
  [[D-043-tlaps-for-linux-arm64-is-built-from-a-fork-of-tlapm-and-the-changes-go-upstream]]
  (accepted): there is no time box and no fallback.
- The fork belongs to the owner's account; pushing to it changes shared
  state and needs the owner's go.
- The spike may start at any time; only [[stage-04-the-release]] waits for
  its result.
