---
note_id: "20261110130000015"
created: 2026-11-10
language: en
type: note
subtype: workstream
retention: active
aliases:
  - "WS-00010"
implements:
  - "[[REQ-00017-validate-a-model-directory]]"
  - "[[REQ-00036-resolve-modules-across-listed-directories-and-dependencies]]"
  - "[[REQ-00022-report-held-and-active-status]]"
  - "[[REQ-00038-keep-every-expected-violations-counterexample-and-compare-it-structurally]]"
verifies:
  - "[[SC-00021-an-undeclared-configuration-is-reported]]"
  - "[[SC-00022-two-listed-modules-with-one-name-are-refused]]"
  - "[[SC-00023-a-held-model-with-an-evidences-anchor-is-reported]]"
  - "[[INV-00011-a-judged-run-writes-only-under-the-scratch-directory]]"
  - "[[INV-00015-a-held-model-carries-no-evidences-anchor-and-reports-as-held]]"
  - "[[INV-00017-the-manifest-and-the-directory-name-the-same-files]]"
  - "[[INV-00021-every-module-reference-resolves-to-exactly-one-source]]"
  - "[[INV-00029-anchor-slugs-are-well-formed-and-unique-within-the-mount]]"
  - "[[INV-00034-a-kept-counterexample-must-match-the-run-structurally-unless-it-is-rewritten]]"
depends_on:
  - "[[WS-00009-validate-the-manifest-and-its-checks]]"
agent: "software-engineer-go"
status: planned
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# WS-00010 — Validate the directory, the modules and the references

Stage: [[stage-02-the-standard]].

## Outcome

Validation also checks the directory against the manifest, parses every
module with the pinned SANY, resolves every module a model extends or
instantiates across the listed paths, its source dependencies, the standard
modules and the declared libraries serving each check's tool, checks note
references and anchors, and reports every file under `counterexamples/` that
no check expecting a violation owns as an orphan. It writes nothing outside
`.build/`.

## Scope

In:

- the directory listing against the manifest, with the generated-file
  exception
- module parsing and resolution, library declarations and shadowing
- references, anchors and the held-model anchor rule
- orphan kept files

Out:

- deleting any file: the tool never deletes a kept counterexample
  ([[D-046-the-trace-of-every-expected-violation-is-kept-in-the-repository-and-written-only-by-the-tool]])

## Done when

- [[SC-00021-an-undeclared-configuration-is-reported]],
  [[SC-00022-two-listed-modules-with-one-name-are-refused]] and
  [[SC-00023-a-held-model-with-an-evidences-anchor-is-reported]] pass.
- After validation, `git status` shows no change outside `.build/`
  ([[INV-00011-a-judged-run-writes-only-under-the-scratch-directory]]).

## Notes for the executor

- Resolution:
  [[REQ-00036-resolve-modules-across-listed-directories-and-dependencies]]
  and [[D-034-the-registry-states-which-tools-each-library-serves]];
  references:
  [[D-032-model-links-follow-the-repositorys-documentation-form]]; orphans:
  [[D-039-a-missing-or-unowned-kept-counterexample-is-a-failure]] read with
  [[D-046-the-trace-of-every-expected-violation-is-kept-in-the-repository-and-written-only-by-the-tool]].
  All but D-046 are `proposed`.
- Layout and reserved directories:
  [[D-016-the-manifest-lists-paths-and-two-directories-are-reserved]].
- Rules R3 to R5, R20 to R22 and R25 to R31:
  [[product-specification-model-rules]].
