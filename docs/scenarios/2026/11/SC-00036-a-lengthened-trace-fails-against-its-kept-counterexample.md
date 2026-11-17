---
note_id: "20261110130000068"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00036"
covers:
  - "[[REQ-00038-keep-every-expected-violations-counterexample-and-compare-it-structurally]]"
exercises:
  - "[[INV-00034-a-kept-counterexample-must-match-the-run-structurally-unless-it-is-rewritten]]"
  - "[[INV-00032-a-kept-counterexample-is-written-only-by-the-tool-on-request-or-on-an-unexpected-violation]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "lengthened-trace-fails-against-its-kept-counterexample"
authorship: agent
assistant: claude-fable-5-1
---
# SC-00036 — A lengthened trace fails against its kept counterexample

**Given** the contrast `counter.mutex.no-lock` and its kept file, after a
model change that lengthens the trace by one state

**When** Mira runs the check without the update request

**Then** the verdict is `fail`, reported as "kept counterexample differs",
naming the trace length and the first differing state; the kept file is
unchanged