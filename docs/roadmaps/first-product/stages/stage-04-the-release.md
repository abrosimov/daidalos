---
note_id: "20261110130000005"
created: 2026-11-10
language: en
type: note
subtype: roadmap-item
retention: active
status: in-progress
priority: medium
roadmap: "[[plan]]"
stage_order: 4
depends_on:
  - "[[stage-03-the-judge]]"
problem_card:
options_decided_in: "[[D-049-the-first-product-is-delivered-in-four-stages-with-spikes-beside-them]]"
fpf_patterns: []
authorship: agent
assistant: claude-fable-5-1
---
# Stage 04 — The release

## Objective

One public multi-platform image, `linux/amd64` and `linux/arm64` with
identical tools, TLAPS included, built from mirrored artefacts, tested by
the smoke suite on both platforms and published to GHCR as `0.1.0`: the
acceptance probe of [[formal-verifier]].

## Scope

In:

- TLAPS for `linux/arm64` from the owner's fork, and the pull request
  upstream
- the mirror
- the two-platform build with its licence directory
- the smoke suite
- publication of `0.1.0`
- the spike on Z3 4.8.9 on aarch64

Out:

- the later horizons of
  [[D-013-the-first-product-is-the-image-the-template-and-the-rules]]: the
  host CLI, packages, `doctor`, the CI tiers, performance work, migration of
  apme and nomos
- moving the tlapm pin to an upstream commit after the pull request is
  merged

## Deliverable

`ghcr.io/abrosimov/<name>:0.1.0`, pullable by anyone. Work streams:
[[WS-00023-tlaps-for-linux-arm64-from-the-fork]],
[[WS-00024-the-mirror-of-pinned-artefacts]],
[[WS-00025-the-two-platform-build]], [[WS-00026-the-smoke-suite]],
[[WS-00027-publication-to-ghcr-as-0-1-0]]; spike
[[WS-00022-spike-z3-4-8-9-on-aarch64]].

## Inputs from the concept

- [[product-specification-image]] — section "Building and publishing"
- [[domain-model-execution-and-supply]] — ImageRelease
- [[domain-analysis]] — the quality metrics the smoke suite measures

## Ordering

Waits on [[stage-03-the-judge]] and on the result of the spike
[[WS-00022-spike-z3-4-8-9-on-aarch64]], which may have run at any earlier
time. Nothing waits on it within this roadmap.

## Entry work

Not yet written: the owner writes it when opening the stage. Known now:

- Proposed decisions the stage rests on:
  [[D-023-tools-are-pinned-in-one-file-and-mirrored]],
  [[D-026-the-image-is-published-to-ghcr-with-immutable-version-tags]],
  [[D-030-a-rolling-upstream-build-is-pinned-by-its-build-tag-and-commit]].
- The result of the spike [[WS-00022-spike-z3-4-8-9-on-aarch64]].
- The answer to [[OQ-006-the-repository-name-and-its-candidates]], which
  names the image and the packages.
- The remote repository exists
  ([[D-041-the-default-branch-is-master-and-work-lands-on-it-until-a-remote-exists]]);
  the mirror and the release live there. It is `abrosimov/daidalos`
  ([[D-050-the-repository-is-called-daidalos]],
  [[D-051-the-remote-is-daidalos-and-work-is-delivered-by-pull-request]]),
  governed through the owner's `gh-repo-settings` repository and never by
  hand on GitHub. Publication needs it public
  ([[D-011-the-repository-is-public]]) and GitHub Actions enabled in its
  entry, since the release workflow runs there.
- The owner's go for the pull request to `tlaplus/tlapm` and for
  publication.

## Completion evidence at roadmap level

- Every work stream of the stage is done.
- `0.1.0` is published and an anonymous pull succeeds on both platforms.
- The owner's word that the first product is delivered.

## Evidence

- The owner's brief of 2026-11-10, relayed through this session, fixing the
  four stages, their content and the spikes (recorded as
  [[D-049-the-first-product-is-delivered-in-four-stages-with-spikes-beside-them]]),
  and the session's assignment of executing roles.
