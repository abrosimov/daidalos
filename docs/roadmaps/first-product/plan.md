---
note_id: "20261110130000001"
created: 2026-11-10
language: en
type: note
subtype: plan
retention: active
roadmap_name: first-product
fpf_patterns: []
authorship: agent
assistant: claude-fable-5-1
---
# Plan — The first product of formal-verifier

This roadmap delivers the first product of [[formal-verifier]] — the image,
the template model directory and the rules
([[D-013-the-first-product-is-the-image-the-template-and-the-rules]]) — as
four stages a user can take up one after another: the wrapper, the standard,
the judge and the release. Spikes run beside the stages, each ending in a
recorded result. The decision that makes the plan high-level is
[[D-049-the-first-product-is-delivered-in-four-stages-with-spikes-beside-them]]:
the plan is the stages, each usable on its own, not a dependency graph of
work streams; the work streams and their scenarios hang from the stage
notes. No stage has a date
([[D-044-the-first-product-has-no-cycle-and-no-cut-order]]).

## Problem card

No problem card exists for this project yet. The problem is stated in the
concept [[formal-verifier]].

## Stages

| Order | Stage | Depends on | Parallel with | Status |
| --- | --- | --- | --- | --- |
| 1 | [[stage-01-the-wrapper]] | — | — | planned |
| 2 | [[stage-02-the-standard]] | [[stage-01-the-wrapper]] | — | planned |
| 3 | [[stage-03-the-judge]] | [[stage-02-the-standard]] | — | planned |
| 4 | [[stage-04-the-release]] | [[stage-03-the-judge]] | — | planned |

## How a stage opens and closes

The owner's word opens a stage
([[D-049-the-first-product-is-delivered-in-four-stages-with-spikes-beside-them]]).
On opening, the stage note's entry work is written: the proposed decisions
the stage rests on are accepted or replaced — the stage note lists them,
since a proposed decision may not be built on — and the spikes the stage
needs have their recorded results. A stage closes when every one of its work
streams is done — its scenarios pass and the invariants it verifies carry
evidence — and the owner says the stage's deliverable is handed over. Stages
01 to 03 are `linux/amd64` only and nothing is published before Stage 04.

**Gaps for the owner.**

- No requirement covers the vector a witness check writes or the journal
  schema
  ([[D-047-one-protobuf-family-carries-traces-evidence-vectors-and-journals]]);
  [[WS-00020-vectors-from-witness-checks]] and
  [[WS-00008-the-trace-evidence-and-journal-schemas]] link the nearest
  requirements ([[REQ-00019-run-declared-checks-and-judge-their-outcomes]],
  [[REQ-00020-write-the-record-of-a-run]]). Where a vector is kept is not
  decided;
  [[INV-00011-a-judged-run-writes-only-under-the-scratch-directory]]
  confines it to `.build/`.
- Requirement bodies still carry text later decisions void: row 5 of
  [[REQ-00017-validate-a-model-directory]] (rule R23 as a policy) and the
  reference to INV-00013 in
  [[REQ-00033-keep-implicit-tool-output-in-scratch-and-write-as-the-directory-owner]]
  under
  [[D-046-the-trace-of-every-expected-violation-is-kept-in-the-repository-and-written-only-by-the-tool]];
  the arm64 row of [[REQ-00012-check-proofs-with-tlaps]] and the exception
  of [[REQ-00024-two-platforms-with-identical-tools]] under
  [[D-043-tlaps-for-linux-arm64-is-built-from-a-fork-of-tlapm-and-the-changes-go-upstream]];
  the coverage mode of [[REQ-00023-ship-a-template-model-directory]] under
  [[D-048-a-judged-coverage-check-has-no-exception-list-and-the-configuration-defines-the-scenario]].
  The work streams read them with those decisions; successor requirements
  would state that reading.
- Stage 01 is to be handed to users at once, but with no remote repository
  ([[D-041-the-default-branch-is-master-and-work-lands-on-it-until-a-remote-exists]])
  and no publication before Stage 04, it reaches them only as an image built
  locally from the repository. The remote is created and governed through
  the owner's `gh-repo-settings` repository (an entry in
  `stacks/abrosimov/repositories.tf`, delivered as a pull request and
  applied by its CI; default branch `master`; a new repository is generated
  from `repo-template` with an Apache-2.0 licence, a Renovate preset and a
  CI workflow with the `required` check). A repository `abrosimov/daidalos`
  already exists there — private, created 2026-10-22, one initial commit
  holding a `.gitignore`, described as "formal system modelling tooling
  based on TLA+ family", declared in `gh-repo-settings` as `"daidalos" = {}`
  since its commit `c297e01` of 2026-11-01. It is this project's remote
  ([[D-050-the-repository-is-called-daidalos]]); it already has an initial
  commit, so the local history is rebased onto it rather than pushed as is,
  and work is delivered by pull request from now on
  ([[D-051-the-remote-is-daidalos-and-work-is-delivered-by-pull-request]]).
  Its visibility becomes public ([[D-011-the-repository-is-public]]) when
  the owner makes it so.
- The tla2tools pin of
  [[D-030-a-rolling-upstream-build-is-pinned-by-its-build-tag-and-commit]]
  names a build that upstream deletes on its next push, and the mirror
  arrives only in Stage 04. If the bytes are gone at the first build, Stage
  01 pins the build it finds under D-030's own rule, which changes the pin
  the owner accepts with D-030.
- The packages and the image carry `<name>`
  ([[OQ-006-the-repository-name-and-its-candidates]]); Stages 01 to 03 use
  the working name, and the answer is needed before Stage 04 publishes.

## Evidence

- The owner's brief of 2026-11-10, relayed through this session, fixing the
  four stages, their content and the spikes (recorded as
  [[D-049-the-first-product-is-delivered-in-four-stages-with-spikes-beside-them]]),
  and the session's assignment of executing roles.
- The vault read at commit `49930f2` of `master` with the notes of
  2026-11-10 not yet committed: the concept package, decisions D-001 to
  D-049 outside the graveyard, OQ-002, OQ-003, OQ-005, OQ-006, and every
  requirement and invariant outside the graveyard.
