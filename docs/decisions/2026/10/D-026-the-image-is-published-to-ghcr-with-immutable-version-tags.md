---
note_id: "20261031150000126"
created: 2026-10-31
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-026"
status: accepted
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-026: The image is published to GitHub's registry under immutable version tags

## Decision

- The image is `ghcr.io/abrosimov/<name>` ([[OQ-001-the-repository-name]]),
  publicly pullable without login.
- Each release has a semantic version tag that is never moved; the release
  notes carry the multi-platform digest and the full table of pins.
- The image's labels carry the version of every tool and the commit it was
  built from; a moving `latest` tag may exist for convenience, but no
  documentation or template refers to it.
- A new tool pin is a new image version.

## Rationale

The repository is on GitHub and public
([[D-011-the-repository-is-public]]); its registry needs no second account,
and Apalache publishes there. An immutable tag is what lets Otto cite a
verdict and an owner rerun it
([[REQ-00026-results-are-reproducible]]). Rivals considered: Docker Hub
(a second account and its pull limits for anonymous users); tags named after
a tool version (several tools, so no single tool's version names the image).
What would overturn it: a registry requirement of a consumer that GHCR
cannot meet.

## Consequences

- [[REQ-00028-anyone-can-pull-it]].
- The template and the rules always show a pinned version tag.

## Sources

- Apalache `docs/src/apalache/installation/docker.md`, fetched 2026-10-31.
- <https://docs.docker.com/build/ci/github-actions/multi-platform/>,
  fetched 2026-10-31.
