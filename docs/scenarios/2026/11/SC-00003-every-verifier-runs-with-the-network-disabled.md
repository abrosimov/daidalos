---
note_id: "20261110130000035"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00003"
covers:
  - "[[REQ-00027-runs-without-network]]"
exercises:
  - "[[INV-00020-no-run-reads-outside-the-mount-and-the-image]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "verifiers-without-network"
authorship: agent
assistant: claude-fable-5-1
---
# SC-00003 — Every verifier runs with the network disabled

**Given** the `linux/amd64` image of [[stage-01-the-wrapper]] and the
template directory mounted as the working directory

**When** Otto calls each verifier — SANY, TLC, the PlusCal translator,
Apalache and TLAPS — once with `--network none`

**Then** every call ends with the tool's own result; none fails for want of
a network, and nothing is fetched at run time