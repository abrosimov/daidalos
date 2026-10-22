---
note_id: 20261022211012
created: 2026-10-22
language: en
type: note
subtype: decision
retention: active
aliases:
  - "D-00012"
status: proposed
supersedes: []
superseded_by: []
fpf_patterns:  - "SYSE.30"
---
# D-00012 — The image and the packages are built by GoReleaser from one pin file

## Decision

One GoReleaser job builds the CLI for `linux` and `darwin`, `amd64` and
`arm64`, reproducibly, with sha256 checksums, and the `full` image for
`linux/amd64` and `linux/arm64` with `dockers_v2`. The Dockerfile installs a
Java runtime and runs the built CLI's `tools fetch` against the embedded
`pins.txtpb`, the single input of both artefacts. Release notes list the
pins.

## Rivals

A Dockerfile with its own download URLs: two lists that drift. The classic
`dockers` and `docker_manifests` blocks: deprecated since GoReleaser 2.12.
An image built outside GoReleaser: a second release path.

## Consequences

A tool upgrade is one file and a run of the adopters' gates. TLAPS has no
`linux/arm64` binary: build from source there, or ship without it on that
platform ([[distribution-and-pinning]]). Signing and a Homebrew cask are
later additions.

## Evidence

GoReleaser `dockers_v2` documentation and release `v2.18.3`; TLAPS release
`1.6.0-pre` assets (`x86_64-linux-gnu` and `arm64-darwin` only). Fetched
2026-10-22.
