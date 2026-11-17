---
note_id: "20261110130000071"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00039"
covers:
  - "[[REQ-00019-run-declared-checks-and-judge-their-outcomes]]"
exercises:
  - "[[INV-00011-a-judged-run-writes-only-under-the-scratch-directory]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "witness-declaring-a-projection-writes-a-vector"
authorship: agent
assistant: claude-fable-5-1
---
# SC-00039 — A witness check that declares a projection writes a vector

**Given** a witness check of the template that declares `project` with an
event variable, an observation variable and hidden variables

**When** Otto runs it judged

**Then** the run writes, under `.build/`, a `Vector` of `<name>.vector.v0`
whose steps carry the values of the two named variables as event and
observation, and no hidden variable appears in it

## Notes

No requirement names the vector yet; see "Gaps for the owner" in [[plan]].