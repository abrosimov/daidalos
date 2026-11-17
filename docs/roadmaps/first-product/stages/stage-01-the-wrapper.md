---
note_id: "20261110130000002"
created: 2026-11-10
language: en
type: note
subtype: roadmap-item
retention: active
status: in-progress
priority: medium
roadmap: "[[plan]]"
stage_order: 1
depends_on: []
problem_card:
options_decided_in: "[[D-049-the-first-product-is-delivered-in-four-stages-with-spikes-beside-them]]"
fpf_patterns: []
authorship: agent
assistant: claude-fable-5-1
---
# Stage 01 — The wrapper

## Objective

A person or an agent with Docker on a `linux/amd64` host runs any bundled
verifier by name against a mounted directory, under the documented defaults,
asks the image what it contains, builds and tests it with one Taskfile, and
has a template model directory to try the verifiers on. Nothing of this
existed before.

## Scope

In:

- the `linux/amd64` image with the pinned tools, verified by sha256
- the pins and registry schemas and their first files
- the entrypoint's pass-through: verifier dispatch, defaults, process
  supervision, ownership, exit codes
- the `tools` report
- the Taskfile
- the template directory without a manifest
- the check of tlapm's Isabelle-install at the first build
  ([[D-043-tlaps-for-linux-arm64-is-built-from-a-fork-of-tlapm-and-the-changes-go-upstream]])

Out:

- the manifest and every manifest-driven command ([[stage-02-the-standard]],
  [[stage-03-the-judge]])
- `linux/arm64`, the mirror, the licence directory and publication
  ([[stage-04-the-release]])
- the later horizons of
  [[D-013-the-first-product-is-the-image-the-template-and-the-rules]]

## Deliverable

The image, built from the repository by the Taskfile and handed to users as
a local build, and the template directory in the repository. Work streams:
[[WS-00001-pins-and-library-registry-schemas-with-the-first-pins]],
[[WS-00002-the-linux-amd64-image-and-the-taskfile]],
[[WS-00003-verifier-dispatch-with-the-documented-defaults]],
[[WS-00004-process-supervision-file-ownership-and-exit-codes]],
[[WS-00005-the-tools-report]],
[[WS-00006-the-template-directory-without-a-manifest]].

## Inputs from the concept

- [[product-specification-image]] — what the image holds and what
  pass-through does
- [[domain-analysis-verifier-behaviour]] — the exit codes and implicit
  outputs the defaults answer
- [[domain-model-execution-and-supply]] — VerifierInvocation, PinSet and
  LibraryRegistry
- [[product-specification-libraries]] — the registry
- [[product-specification-model-directory]] — the template's layout

## Ordering

The first stage; it waits on nothing. No spike is needed by it. The spike
[[WS-00022-spike-z3-4-8-9-on-aarch64]] (Z3 4.8.9 on aarch64) touches only
the owner's fork and may run beside it. [[stage-02-the-standard]] waits on
it.

## Entry work

Not yet written: the owner writes it when opening the stage. Known now:

- Proposed decisions the stage rests on:
  [[D-016-the-manifest-lists-paths-and-two-directories-are-reserved]] (the
  scratch directory `.build/`),
  [[D-023-tools-are-pinned-in-one-file-and-mirrored]] (one pins file; its
  mirror waits for [[stage-04-the-release]]),
  [[D-027-the-entrypoint-stays-the-parent-of-the-tool-it-starts]],
  [[D-029-pass-through-adds-a-fixed-documented-set-of-defaults]],
  [[D-030-a-rolling-upstream-build-is-pinned-by-its-build-tag-and-commit]],
  [[D-034-the-registry-states-which-tools-each-library-serves]],
  [[D-035-the-first-products-domain-is-four-bounded-contexts]].
- The owner's fork of `tlaplus/tlapm` exists and its release carries the
  `x86_64-linux-gnu` archive of the commit to pin
  ([[D-043-tlaps-for-linux-arm64-is-built-from-a-fork-of-tlapm-and-the-changes-go-upstream]]).
- The working name stands for `<name>` while
  [[OQ-006-the-repository-name-and-its-candidates]] is open.

## Completion evidence at roadmap level

- Every work stream of the stage is done: its scenarios pass and its
  invariants carry evidence.
- The image builds with the Taskfile from a clean checkout.
- The Isabelle-install observation of
  [[WS-00002-the-linux-amd64-image-and-the-taskfile]] is recorded.
- The owner's word that the stage is handed over.

## Evidence

- The owner's brief of 2026-11-10, relayed through this session, fixing the
  four stages, their content and the spikes (recorded as
  [[D-049-the-first-product-is-delivered-in-four-stages-with-spikes-beside-them]]),
  and the session's assignment of executing roles.
