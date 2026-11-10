---
note_id: "20261110130000007"
created: 2026-11-10
language: en
type: note
subtype: workstream
retention: active
aliases:
  - "WS-00002"
implements:
  - "[[REQ-00025-every-artefact-is-verified-by-sha256]]"
  - "[[REQ-00027-runs-without-network]]"
  - "[[REQ-00012-check-proofs-with-tlaps]]"
verifies:
  - "[[SC-00002-a-wrong-digest-stops-the-image-build]]"
  - "[[SC-00003-every-verifier-runs-with-the-network-disabled]]"
  - "[[INV-00008-every-external-artefact-matches-its-pinned-sha256]]"
  - "[[INV-00020-no-run-reads-outside-the-mount-and-the-image]]"
depends_on:
  - "[[WS-00001-pins-and-library-registry-schemas-with-the-first-pins]]"
agent: "software-engineer-go"
status: planned
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# WS-00002 — The linux/amd64 image and the Taskfile

Stage: [[stage-01-the-wrapper]].

## Outcome

A Taskfile task builds a `linux/amd64` image that holds the tools of
[[D-004-the-tools-inside]] at their pins — `tla2tools.jar`, Apalache, tlapm
with its back ends from the release of the owner's fork, Community Modules
and one JDK — each verified by sha256 in Go before it enters the image;
other tasks run the repository's tests. The first build also records two
facts upstream does not document: whether the pinned tlapm accepts
`--strict`, and what tlapm's Isabelle-install contains.

## Scope

In:

- the image build recipe and the Go step that verifies every artefact
  against its pin
- the Taskfile: build the image, run the tests
- the build-time refusal of a tlapm that does not accept `--strict`
  ([[D-030-a-rolling-upstream-build-is-pinned-by-its-build-tag-and-commit]])
- the observation of tlapm's Isabelle-install, recorded with the build log

Out:

- the entrypoint's behaviour
  ([[WS-00003-verifier-dispatch-with-the-documented-defaults]],
  [[WS-00004-process-supervision-file-ownership-and-exit-codes]])
- `linux/arm64`, the multi-platform image and the licence directory
  ([[WS-00025-the-two-platform-build]])
- the mirror ([[WS-00024-the-mirror-of-pinned-artefacts]]) and publication
  ([[WS-00027-publication-to-ghcr-as-0-1-0]])

## Done when

- [[SC-00002-a-wrong-digest-stops-the-image-build]] and
  [[SC-00003-every-verifier-runs-with-the-network-disabled]] pass.
- The build log names the fork commit and the digest of the amd64 tlapm
  archive.
- The Isabelle-install observation is recorded: if it is Poly/ML with the
  Pure, TLA+ and Options heaps, without `bin/isabelle` and without a JVM,
  the record says that assumption A5 and risk R3 of [[domain-analysis]] fall
  away; bash stays in the image for `apalache-mc`.

## Notes for the executor

- Toolchain: [[D-001-the-toolchain-is-go-with-kong-and-task]]. The image
  recipe and workflow files are build recipes, not tooling; the verification
  step is Go.
- tlapm source and the Isabelle check:
  [[D-043-tlaps-for-linux-arm64-is-built-from-a-fork-of-tlapm-and-the-changes-go-upstream]]
  (consequences). Pins:
  [[WS-00001-pins-and-library-registry-schemas-with-the-first-pins]].
- What the image holds: [[product-specification-image]], section "What is
  inside", read with
  [[D-027-the-entrypoint-stays-the-parent-of-the-tool-it-starts]] (bash
  stays for `apalache-mc`).
- Nothing is published and nothing is fetched at run time
  ([[REQ-00027-runs-without-network]]); the stage is `linux/amd64` only
  ([[D-049-the-first-product-is-delivered-in-four-stages-with-spikes-beside-them]]).
