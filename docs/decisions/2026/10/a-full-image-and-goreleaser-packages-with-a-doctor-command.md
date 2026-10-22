---
note_id: 20261022211007
created: 2026-10-22
language: en
type: note
subtype: decision
retention: active
aliases:
  - "D-00007"
status: accepted
supersedes: []
superseded_by: []
fpf_patterns: []
---
# D-00007 — Distribution is one full Docker image and GoReleaser packages, with a doctor command

## Decision

daidalos ships two ways. One public `full` Docker image with everything,
TLAPS included, for `linux/amd64` and `linux/arm64`; size is not a concern
yet. For use without Docker, GoReleaser builds the CLI for Linux and macOS;
the CLI fetches the pinned tools itself, verifies them by sha256, and has a
`doctor` command that checks the host.

## Consequences

- One pin file is the source of both: the image is built by installing exactly
  what the CLI would fetch, so a check reports the same result in either.
- A tool whose upstream republishes an asset under the same tag (tla2tools
  `v1.8.0`, tlapm pre-releases) is pinned by digest, not by tag; the upgrade
  path records the new digest.
- `doctor` reports the host's Java, the pinned tools present and missing,
  their digests, and the TLAPS back ends it can find.

## Evidence

- The owner's task statement "Prompt: plan a TLA+ toolkit repository", received 2026-10-22, § "What I have decided": the points there are settled; a concern with one is raised in a sentence.
