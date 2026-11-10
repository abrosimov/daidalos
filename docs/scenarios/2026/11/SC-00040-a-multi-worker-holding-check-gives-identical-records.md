---
note_id: "20261110130000072"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00040"
covers:
  - "[[REQ-00026-results-are-reproducible]]"
  - "[[REQ-00020-write-the-record-of-a-run]]"
exercises:
  - "[[INV-00018-two-judged-runs-give-byte-identical-records]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by: []
authorship: agent
assistant: claude-fable-5-1
---
# SC-00040 — A multi-worker holding check gives identical records

**Given** a holding TLC check run with more than one worker

**When** Otto runs it judged twice with the same image

**Then** the two run records are identical byte for byte

## Notes

If the state counts differ between the runs, the failure is the spike's
result and the mitigation of risk R7 of [[domain-model]] applies: the record
omits `states_generated` for such checks.