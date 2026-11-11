---
note_id: "20261110130000061"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00029"
covers:
  - "[[REQ-00010-simulate-with-apalache]]"
  - "[[REQ-00026-results-are-reproducible]]"
exercises:
  - "[[INV-00018-two-judged-runs-give-byte-identical-records]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by: []
authorship: agent
assistant: claude-fable-5-1
---
# SC-00029 — Two Apalache simulations with one seed explore the same runs

**Given** a template module annotated for Apalache and one `simulate`
command line with `--max-run`, `--length` and a seed

**When** Mira runs that command line twice with the same image

**Then** the runs explored and the results reported are the same both times

## Notes

If the pinned Apalache takes no seed, the scenario cannot pass; that is the
spike's result, and the template carries no Apalache `SIMULATE` check (risk
R8 of [[domain-model]]).