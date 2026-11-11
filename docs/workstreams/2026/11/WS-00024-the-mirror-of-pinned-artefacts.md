---
note_id: "20261110130000029"
created: 2026-11-10
language: en
type: note
subtype: workstream
retention: active
aliases:
  - "WS-00024"
implements:
  - "[[REQ-00025-every-artefact-is-verified-by-sha256]]"
  - "[[REQ-00026-results-are-reproducible]]"
verifies:
  - "[[SC-00043-a-release-rebuilds-from-the-mirror-after-upstream-moved]]"
  - "[[INV-00008-every-external-artefact-matches-its-pinned-sha256]]"
depends_on:
  - "[[WS-00001-pins-and-library-registry-schemas-with-the-first-pins]]"
  - "[[WS-00002-the-linux-amd64-image-and-the-taskfile]]"
agent: "software-engineer-go"
status: planned
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# WS-00024 — The mirror of pinned artefacts

Stage: [[stage-04-the-release]].

## Outcome

Every verified upstream artefact is attached to this repository's own
release, the pins carry the mirror's addresses, and a build reads upstream
first and the mirror when upstream no longer serves the pinned bytes — the
mirror alone for artefacts published under a moving tag. tlapm's mirror is
the fork's release.

## Scope

In:

- the mirror release and its upload
- the build's choice between upstream and mirror
- mirror addresses in the pins

Out:

- publication of the image ([[WS-00027-publication-to-ghcr-as-0-1-0]])

## Done when

- [[SC-00043-a-release-rebuilds-from-the-mirror-after-upstream-moved]]
  passes.

## Notes for the executor

- Proposed: [[D-023-tools-are-pinned-in-one-file-and-mirrored]],
  [[D-030-a-rolling-upstream-build-is-pinned-by-its-build-tag-and-commit]].
  Accepted:
  [[D-043-tlaps-for-linux-arm64-is-built-from-a-fork-of-tlapm-and-the-changes-go-upstream]].
- The mirror needs the remote repository
  ([[D-041-the-default-branch-is-master-and-work-lands-on-it-until-a-remote-exists]])
  and its name ([[OQ-006-the-repository-name-and-its-candidates]]).
