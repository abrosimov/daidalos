---
note_id: "20261110130000024"
created: 2026-11-10
language: en
type: note
subtype: workstream
retention: active
aliases:
  - "WS-00019"
implements:
  - "[[REQ-00038-keep-every-expected-violations-counterexample-and-compare-it-structurally]]"
  - "[[REQ-00023-ship-a-template-model-directory]]"
verifies:
  - "[[SC-00036-a-lengthened-trace-fails-against-its-kept-counterexample]]"
  - "[[SC-00037-an-unexpected-violation-leaves-an-orphan-that-blocks-the-next-run]]"
  - "[[SC-00038-a-witness-without-a-kept-counterexample-fails]]"
  - "[[INV-00032-a-kept-counterexample-is-written-only-by-the-tool-on-request-or-on-an-unexpected-violation]]"
  - "[[INV-00033-every-expected-violation-keeps-its-counterexample-and-no-policy-is-declared]]"
  - "[[INV-00034-a-kept-counterexample-must-match-the-run-structurally-unless-it-is-rewritten]]"
depends_on:
  - "[[WS-00018-the-check-command-and-the-run-record]]"
  - "[[WS-00010-validate-the-directory-the-modules-and-the-references]]"
agent: "software-engineer-go"
status: planned
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# WS-00019 — Kept counterexamples

Stage: [[stage-03-the-judge]].

## Outcome

For every check expecting a violation, a judged run compares the produced
counterexample with `counterexamples/<check id>.json` structurally —
regression key and canonical trace — and fails the check when the file is
missing or differs; `--update-kept` rewrites the files of the selected
checks whose outcome matched, and nothing else; a violated holding check
writes its trace there and fails. The template's kept files are written by
the tool and committed, so that the template validates and every check
passes.

## Scope

In:

- the commands CompareKept, RewriteKept and RecordUnexpected of
  [[domain-model-kept-counterexample]]
- the template's kept counterexamples, written by the tool

Out:

- deleting a kept file, which the tool never does

## Done when

- [[SC-00036-a-lengthened-trace-fails-against-its-kept-counterexample]],
  [[SC-00037-an-unexpected-violation-leaves-an-orphan-that-blocks-the-next-run]]
  and [[SC-00038-a-witness-without-a-kept-counterexample-fails]] pass, as do
  the other rows of
  [[REQ-00038-keep-every-expected-violations-counterexample-and-compare-it-structurally]].
- The template validates and every check passes on `linux/amd64` (rows 2 and
  3 of [[REQ-00023-ship-a-template-model-directory]]).

## Notes for the executor

- Accepted:
  [[D-046-the-trace-of-every-expected-violation-is-kept-in-the-repository-and-written-only-by-the-tool]],
  [[D-047-one-protobuf-family-carries-traces-evidence-vectors-and-journals]].
  Proposed: [[D-039-a-missing-or-unowned-kept-counterexample-is-a-failure]],
  [[D-040-a-judged-run-starts-only-on-a-valid-model-and-runs-on-a-snapshot]].
- Rules: [[product-specification-counterexample-rules]]; the record names
  the key field or the first differing state.
