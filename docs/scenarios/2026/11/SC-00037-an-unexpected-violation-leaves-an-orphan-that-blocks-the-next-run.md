---
note_id: "20261110130000069"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00037"
covers:
  - "[[REQ-00038-keep-every-expected-violations-counterexample-and-compare-it-structurally]]"
exercises:
  - "[[INV-00032-a-kept-counterexample-is-written-only-by-the-tool-on-request-or-on-an-unexpected-violation]]"
  - "[[INV-00034-a-kept-counterexample-must-match-the-run-structurally-unless-it-is-rewritten]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "unexpected-violation-leaves-an-orphan-that-blocks-the-next-run"
authorship: agent
assistant: claude-fable-5-1
---
# SC-00037 — An unexpected violation leaves an orphan that blocks the next run

**Given** the holding check `counter.mutex`, after a change that breaks the
lock

**When** Mira runs `check '*'`

**Then** `counter.mutex` is `fail` and `counterexamples/counter.mutex.json`
is written; that file is an orphan, which the next validation reports and
because of which the next `check` refuses to start

## Notes

The two ways out — the check becomes a finding, or the author repairs the
model and deletes the file — are rows of
[[REQ-00038-keep-every-expected-violations-counterexample-and-compare-it-structurally]]
that the tests of [[WS-00019-kept-counterexamples]] cover.