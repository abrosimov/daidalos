---
note_id: "20261110130000028"
created: 2026-11-10
language: en
type: note
subtype: workstream
retention: active
aliases:
  - "WS-00023"
implements:
  - "[[REQ-00024-two-platforms-with-identical-tools]]"
  - "[[REQ-00012-check-proofs-with-tlaps]]"
verifies:
  - "[[SC-00042-the-template-proof-is-proved-alike-on-both-platforms]]"
  - "[[INV-00010-both-platforms-carry-the-same-tool-and-back-end-versions]]"
  - "[[INV-00022-a-proof-is-proved-only-with-no-failed-or-omitted-obligation]]"
depends_on:
  - "[[WS-00022-spike-z3-4-8-9-on-aarch64]]"
  - "[[WS-00002-the-linux-amd64-image-and-the-taskfile]]"
agent: "software-engineer-go"
status: in-progress
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# WS-00023 — TLAPS for linux/arm64 from the fork

Stage: [[stage-04-the-release]].

## Outcome

The fork's release publishes both Linux tlapm archives of one commit; the
pins name that commit and both digests; the arm64 image carries tlapm with
the back-end versions of the amd64 one; and the fork's three changes are
proposed to `tlaplus/tlapm` as a pull request.

## Scope

In:

- the fork's release of both Linux archives
- the tlapm pins for both platforms
- the pull request upstream

Out:

- the multi-platform image ([[WS-00025-the-two-platform-build]])
- moving the pin to an upstream commit after a merge

## Done when

- [[SC-00042-the-template-proof-is-proved-alike-on-both-platforms]] passes.
- The pull request is open upstream.

## Notes for the executor

-
  [[D-043-tlaps-for-linux-arm64-is-built-from-a-fork-of-tlapm-and-the-changes-go-upstream]]
  (accepted); [[REQ-00024-two-platforms-with-identical-tools]] reads
  "identical" for TLAPS as the same fork commit and back-end versions.
- Opening the pull request is externally visible and needs the owner's go.
