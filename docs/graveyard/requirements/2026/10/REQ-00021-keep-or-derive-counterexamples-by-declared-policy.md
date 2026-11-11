---
note_id: "20261031150000321"
created: 2026-10-31
language: en
type: note
subtype: requirement
retention: buried
aliases:
  - "REQ-00021"
kind: functional
serves:
  - "[[formal-verifier#Mira the model author]]"
status: superseded
supersedes: []
superseded_by:
  - "[[REQ-00038-keep-every-expected-violations-counterexample-and-compare-it-structurally]]"
anchored_by: []
authorship: agent
assistant: claude-fable-5-1
---
# REQ-00021 — Keep or derive counterexamples as the model declares

## Need

apme keeps every counterexample of a contrast or a finding and compares it
on every run; nomos keeps none. The tool must serve both without deciding
apme's open question for them
([[D-021-each-model-declares-its-counterexample-policy]]).

## Requirement

For a model whose policy keeps traces byte for byte, a judged run compares
each contrast's and finding's trace with its kept file and fails the check
on any difference; an explicit request rewrites the kept files from the run.
For a model whose policy derives traces, a judged run keeps nothing and
writes each trace under `.build/`. Policies the first product does not
implement are refused by validation with a message naming them.

## Acceptance

| Given | When | Then |
|---|---|---|
| policy "kept byte for byte" and `counterexamples/counter.mutex.no-lock.json` matching the run | Mira runs the check | `pass` |
| the same, after a model change that alters the trace | Mira runs the check | `fail`, reported as "kept counterexample differs", with the first differing state |
| the same, with the request to update kept files | Mira runs it | the file is rewritten and the check passes; no other kept file changes |
| policy "derived" | Mira runs the contrast | `pass`; the trace is under `.build/`, nothing under `counterexamples/` |
| policy "record and digest" in the first product | Mira validates | validation refuses it as not yet supported |

## Anchors

- Rules R23 and R24 of [[product-specification-model-rules]]
