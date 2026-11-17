---
note_id: "20261110130000070"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00038"
covers:
  - "[[REQ-00038-keep-every-expected-violations-counterexample-and-compare-it-structurally]]"
exercises:
  - "[[INV-00033-every-expected-violation-keeps-its-counterexample-and-no-policy-is-declared]]"
  - "[[INV-00032-a-kept-counterexample-is-written-only-by-the-tool-on-request-or-on-an-unexpected-violation]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "witness-without-a-kept-counterexample-fails"
authorship: agent
assistant: claude-fable-5-1
---
# SC-00038 — A witness without a kept counterexample fails

**Given** the witness `counter.witness.both-waiting` with no kept file yet

**When** Mira runs it without the update request

**Then** the verdict is `fail`, reported as "no kept counterexample", and no
file is written under `counterexamples/`