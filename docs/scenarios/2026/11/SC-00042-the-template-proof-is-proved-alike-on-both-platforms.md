---
note_id: "20261110130000074"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00042"
covers:
  - "[[REQ-00012-check-proofs-with-tlaps]]"
  - "[[REQ-00024-two-platforms-with-identical-tools]]"
exercises:
  - "[[INV-00010-both-platforms-carry-the-same-tool-and-back-end-versions]]"
  - "[[INV-00022-a-proof-is-proved-only-with-no-failed-or-omitted-obligation]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by: []
authorship: agent
assistant: claude-fable-5-1
---
# SC-00042 — The template's proof is proved alike on both platforms

**Given** the template's proof module and the `linux/amd64` and
`linux/arm64` images of one build

**When** Otto runs its judged proof check on `linux/arm64`

**Then** the same obligations are proved as on `linux/amd64`, and the check
passes

## Notes

Read with
[[D-043-tlaps-for-linux-arm64-is-built-from-a-fork-of-tlapm-and-the-changes-go-upstream]]:
the arm64 row of [[REQ-00012-check-proofs-with-tlaps]] that cites OQ-003 is
void, and no platform gap is admitted.