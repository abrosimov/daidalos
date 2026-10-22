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

One public `full` image, TLAPS included, for `linux/amd64` and
`linux/arm64`; GoReleaser packages for Linux and macOS whose CLI fetches the
pinned tools, verifies them by sha256 and has `doctor`.

## Consequences

- One pin file feeds both; a check reports the same result in either.
- A rolling asset (tla2tools `v1.8.0`, tlapm pre-releases) is pinned by
  digest and reported identity, not by tag.

## Evidence

The owner's task statement of 2026-10-22, § "What I have decided".
