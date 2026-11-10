---
note_id: "20261110130000017"
created: 2026-11-10
language: en
type: note
subtype: workstream
retention: active
aliases:
  - "WS-00012"
implements:
  - "[[REQ-00023-ship-a-template-model-directory]]"
  - "[[REQ-00017-validate-a-model-directory]]"
verifies:
  - "[[SC-00027-the-template-validates-with-no-finding]]"
  - "[[INV-00017-the-manifest-and-the-directory-name-the-same-files]]"
  - "[[INV-00028-the-pluscal-flag-matches-the-module-and-is-checked]]"
depends_on:
  - "[[WS-00006-the-template-directory-without-a-manifest]]"
  - "[[WS-00007-the-manifest-schema-model-v0]]"
  - "[[WS-00013-spike-apalache-on-a-pluscal-translation]]"
  - "[[WS-00014-spike-a-seed-for-apalache-simulate]]"
agent: "formal-model-writer"
status: planned
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# WS-00012 — The template with its manifest

Stage: [[stage-02-the-standard]].

## Outcome

The template gains its manifest: at least one check of every tool and mode
that has an admissible outcome — SANY parse, PlusCal translation current,
TLC exhaustive and simulate, Apalache typecheck, check and test, TLAPS proof
— with one contrast and one witness; no coverage check; an Apalache simulate
check only if the seed spike admits one; an Apalache entry module only if
the PlusCal spike requires one.

## Scope

In:

- the template's manifest, its README and any module the two spikes call for

Out:

- kept counterexamples, written by the tool in
  [[WS-00019-kept-counterexamples]]
- the witness's `project` declaration
  ([[WS-00020-vectors-from-witness-checks]])

## Done when

- [[SC-00027-the-template-validates-with-no-finding]] passes once
  [[WS-00009-validate-the-manifest-and-its-checks]] and
  [[WS-00010-validate-the-directory-the-modules-and-the-references]] land.
- The manifest is laid out by the formatter with no change.

## Notes for the executor

- What the template must contain: section "The template" of
  [[domain-model-model-definition]], read with
  [[D-046-the-trace-of-every-expected-violation-is-kept-in-the-repository-and-written-only-by-the-tool]]
  (no policy) and
  [[D-048-a-judged-coverage-check-has-no-exception-list-and-the-configuration-defines-the-scenario]]
  (no coverage).
- Results to read first:
  [[WS-00013-spike-apalache-on-a-pluscal-translation]] and
  [[WS-00014-spike-a-seed-for-apalache-simulate]].
- Every check passes only from [[stage-03-the-judge]] on; this stream's bar
  is validation.
