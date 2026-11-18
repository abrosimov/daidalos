---
note_id: "20261110130000064"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00032"
covers:
  - "[[REQ-00012-check-proofs-with-tlaps]]"
exercises:
  - "[[INV-00022-a-proof-is-proved-only-with-no-failed-or-omitted-obligation]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "unproved-step-fails-the-judged-proof-check"
authorship: agent
assistant: claude-fable-5-1
---
# SC-00032 — An unproved step fails the judged proof check

**Given** a proof module with a step no back end can prove

**When** Mira runs its judged proof check

**Then** the check fails and the record names the unproved obligation's
location