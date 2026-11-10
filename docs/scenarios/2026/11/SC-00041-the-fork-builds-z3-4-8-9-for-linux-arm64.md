---
note_id: "20261110130000073"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00041"
covers:
  - "[[REQ-00024-two-platforms-with-identical-tools]]"
exercises:
  - "[[INV-00010-both-platforms-carry-the-same-tool-and-back-end-versions]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by: []
authorship: agent
assistant: claude-fable-5-1
---
# SC-00041 — The fork builds Z3 4.8.9 for linux/arm64

**Given** the owner's fork of `tlaplus/tlapm` carrying the three changes of
[[D-043-tlaps-for-linux-arm64-is-built-from-a-fork-of-tlapm-and-the-changes-go-upstream]]

**When** its release workflow runs on `ubuntu-24.04-arm`

**Then** it publishes a Linux arm64 archive whose Z3 is 4.8.9 built from
source and whose Isabelle is Isabelle2025 from the `linux_arm` archive — the
back-end versions of the amd64 archive