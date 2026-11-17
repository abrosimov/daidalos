---
note_id: "20261110130000003"
created: 2026-11-10
language: en
type: note
subtype: roadmap-item
retention: active
status: in-progress
priority: medium
roadmap: "[[plan]]"
stage_order: 2
depends_on:
  - "[[stage-01-the-wrapper]]"
problem_card:
options_decided_in: "[[D-049-the-first-product-is-delivered-in-four-stages-with-spikes-beside-them]]"
fpf_patterns: []
authorship: agent
assistant: claude-fable-5-1
---
# Stage 02 — The standard

## Objective

A model directory has a standard a machine reads: the manifest schema,
validation that reports every broken rule at once, a listing of the declared
checks, the template with its manifest, and the schemas the judge will
write.

## Scope

In:

- the manifest schema `<name>.model.v0`
- the schemas `<name>.trace.v0`, `<name>.evidence.v0` and
  `<name>.journal.v0`
- `validate` and `list`
- copying the template
- the template with its manifest
- the spikes on Apalache with a PlusCal translation and on a seed for
  Apalache `simulate`

Out:

- running and judging checks, kept counterexamples and vectors
  ([[stage-03-the-judge]])
- an expected outcome for TLC `COVERAGE` and
  [[REQ-00005-report-tlc-coverage]]
  ([[OQ-005-whether-a-judged-coverage-check-only-reports-or-requires-every-action-reached]],
  [[D-048-a-judged-coverage-check-has-no-exception-list-and-the-configuration-defines-the-scenario]])
- a writer of the journal and a `validate-trace` command
  ([[D-047-one-protobuf-family-carries-traces-evidence-vectors-and-journals]])

## Deliverable

An image of the same form as [[stage-01-the-wrapper]]'s, adding `validate`,
`list` and `template`; the template validates with no finding. Work streams:
[[WS-00007-the-manifest-schema-model-v0]],
[[WS-00008-the-trace-evidence-and-journal-schemas]],
[[WS-00009-validate-the-manifest-and-its-checks]],
[[WS-00010-validate-the-directory-the-modules-and-the-references]],
[[WS-00011-list-the-checks-and-copy-the-template]],
[[WS-00012-the-template-with-its-manifest]]; spikes
[[WS-00013-spike-apalache-on-a-pluscal-translation]] and
[[WS-00014-spike-a-seed-for-apalache-simulate]].

## Inputs from the concept

- [[product-specification-model-directory]] — the manifest's fields and
  their origins
- [[product-specification-model-rules]] and
  [[product-specification-counterexample-rules]] — the rules validation
  checks
- [[domain-model-model-definition]] — the Model aggregate and the template
- [[domain-model-bridge]] — the manifest field by field and the commands
- [[domain-model-glossary]] — modes and the outcomes each admits

## Ordering

Waits on [[stage-01-the-wrapper]]. The spikes
[[WS-00013-spike-apalache-on-a-pluscal-translation]] and
[[WS-00014-spike-a-seed-for-apalache-simulate]] run beside it, on the image
of Stage 01. [[stage-03-the-judge]] waits on it.

## Entry work

Not yet written: the owner writes it when opening the stage. Known now:

- Proposed decisions the stage rests on:
  [[D-016-the-manifest-lists-paths-and-two-directories-are-reserved]],
  [[D-017-a-check-names-a-configuration-file-on-disk]],
  [[D-019-held-and-active-are-declared-per-model]],
  [[D-032-model-links-follow-the-repositorys-documentation-form]],
  [[D-033-a-tlc-checks-deadlock-setting-lives-in-its-configuration]],
  [[D-034-the-registry-states-which-tools-each-library-serves]],
  [[D-035-the-first-products-domain-is-four-bounded-contexts]],
  [[D-036-an-expected-outcome-is-a-holding-outcome-or-a-violation]],
  [[D-037-a-module-declaration-carries-a-path-and-the-pluscal-flag-only]],
  [[D-038-a-check-carries-exactly-the-options-of-its-tool-and-mode]],
  [[D-039-a-missing-or-unowned-kept-counterexample-is-a-failure]].
- The results of the spikes
  [[WS-00013-spike-apalache-on-a-pluscal-translation]] and
  [[WS-00014-spike-a-seed-for-apalache-simulate]] before the template's
  manifest is written.

## Completion evidence at roadmap level

- Every work stream of the stage is done.
- The template validates with no finding in the image of the stage.
- The owner's word that the stage is handed over.

## Evidence

- The owner's brief of 2026-11-10, relayed through this session, fixing the
  four stages, their content and the spikes (recorded as
  [[D-049-the-first-product-is-delivered-in-four-stages-with-spikes-beside-them]]),
  and the session's assignment of executing roles.
