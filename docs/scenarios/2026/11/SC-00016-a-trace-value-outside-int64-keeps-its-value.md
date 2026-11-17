---
note_id: "20261110130000048"
created: 2026-11-10
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00016"
covers:
  - "[[REQ-00038-keep-every-expected-violations-counterexample-and-compare-it-structurally]]"
exercises:
  - "[[INV-00034-a-kept-counterexample-must-match-the-run-structurally-unless-it-is-rewritten]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "converter-vectors-pass"
authorship: agent
assistant: claude-fable-5-1
---
# SC-00016 — A trace value outside int64 keeps its value

**Given** a trace document whose state holds an integer outside the int64
range

**When** it is read as a `Trace` of `<name>.trace.v0`

**Then** the value is carried in the bigint form and equals the printed
integer; it is neither truncated nor dropped

## Notes

The conformance vectors of
[[WS-00016-converter-conformance-vectors-and-the-vector-schema]] carry such
a document for each converter that can meet one.