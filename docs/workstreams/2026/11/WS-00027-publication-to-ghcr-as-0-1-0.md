---
note_id: "20261110130000032"
created: 2026-11-10
language: en
type: note
subtype: workstream
retention: active
aliases:
  - "WS-00027"
implements:
  - "[[REQ-00028-anyone-can-pull-it]]"
  - "[[REQ-00026-results-are-reproducible]]"
verifies:
  - "[[SC-00048-anyone-pulls-0-1-0-on-both-platforms-with-its-licences]]"
  - "[[SC-00049-the-tag-0-1-0-names-the-digest-its-release-notes-record]]"
  - "[[INV-00009-a-version-tag-names-one-image-digest]]"
depends_on:
  - "[[WS-00026-the-smoke-suite]]"
agent: "software-engineer-go"
status: in-progress
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# WS-00027 — Publication to GHCR as 0.1.0

Stage: [[stage-04-the-release]].

## Outcome

The image is published to the GitHub container registry as `0.1.0`, pullable
without an account, under a tag that is never moved; the release notes carry
the multi-platform digest and the full table of pins.

## Scope

In:

- publication of the image and its release notes

Out:

- a moving `latest` tag in any documentation or template
  ([[D-026-the-image-is-published-to-ghcr-with-immutable-version-tags]])

## Done when

- [[SC-00048-anyone-pulls-0-1-0-on-both-platforms-with-its-licences]] and
  [[SC-00049-the-tag-0-1-0-names-the-digest-its-release-notes-record]] pass.

## Notes for the executor

- [[D-026-the-image-is-published-to-ghcr-with-immutable-version-tags]]
  (`proposed`),
  [[D-045-every-schema-package-carries-the-suffix-v0-and-the-image-starts-at-0-1-0]]
  (tags start at `0.1.0`).
- The image name is `ghcr.io/abrosimov/<name>`
  ([[OQ-006-the-repository-name-and-its-candidates]]).
- Publication is externally visible and needs the owner's go when it
  happens.
