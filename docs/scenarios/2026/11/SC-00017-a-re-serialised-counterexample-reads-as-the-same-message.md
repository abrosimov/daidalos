---
note_id: "20261110130000049"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00017"
covers:
  - "[[REQ-00038-keep-every-expected-violations-counterexample-and-compare-it-structurally]]"
exercises:
  - "[[INV-00034-a-kept-counterexample-must-match-the-run-structurally-unless-it-is-rewritten]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by: []
authorship: agent
assistant: claude-fable-5-1
---
# SC-00017 — A re-serialised counterexample reads as the same message

**Given** a kept counterexample file and a copy of it re-serialised with
other whitespace and another key order

**When** both are read as a `Counterexample` of `<name>.evidence.v0`

**Then** the two messages are equal; no byte of either file is compared

## Notes

The judged comparison of a kept file with a run
([[WS-00019-kept-counterexamples]]) builds on this equality.