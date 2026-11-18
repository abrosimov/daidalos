---
note_id: "20261110130000030"
created: 2026-11-10
language: en
type: note
subtype: workstream
retention: active
aliases:
  - "WS-00025"
implements:
  - "[[REQ-00024-two-platforms-with-identical-tools]]"
  - "[[REQ-00028-anyone-can-pull-it]]"
verifies:
  - "[[SC-00044-both-platform-images-report-the-same-tool-versions]]"
  - "[[INV-00010-both-platforms-carry-the-same-tool-and-back-end-versions]]"
  - "[[INV-00008-every-external-artefact-matches-its-pinned-sha256]]"
depends_on:
  - "[[WS-00023-tlaps-for-linux-arm64-from-the-fork]]"
  - "[[WS-00024-the-mirror-of-pinned-artefacts]]"
agent: "software-engineer-go"
status: in-progress
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# WS-00025 — The two-platform build

Stage: [[stage-04-the-release]].

## Outcome

A GitHub Actions workflow builds each platform natively, `linux/arm64` on
`ubuntu-24.04-arm`, and merges the two into one multi-platform image whose
labels carry every tool version and the commit; the image carries a licence
directory with this repository's licence and notice and the licence of every
bundled tool, the parts of the tlapm archive included.

## Scope

In:

- the build workflow
- the image labels
- the licence directory

Out:

- the smoke suite ([[WS-00026-the-smoke-suite]]) and publication
  ([[WS-00027-publication-to-ghcr-as-0-1-0]])

## Done when

- [[SC-00044-both-platform-images-report-the-same-tool-versions]] passes.
- The licence directory lists every bundled tool, Isabelle's retained
  components, Poly/ML, Z3, Zenon and LS4 included.

## Notes for the executor

- Platforms: [[D-009-one-full-public-docker-image-for-amd64-and-arm64]];
  labels:
  [[D-026-the-image-is-published-to-ghcr-with-immutable-version-tags]]
  (`proposed`); licences: [[D-042-the-licence-is-apache-2-0]] and
  [[D-043-tlaps-for-linux-arm64-is-built-from-a-fork-of-tlapm-and-the-changes-go-upstream]].
- Licences inside the tlapm archive: open challenge 4 of
  [[domain-analysis]].
