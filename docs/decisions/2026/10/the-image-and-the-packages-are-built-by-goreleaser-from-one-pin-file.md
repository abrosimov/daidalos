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
fpf_patterns:
  - "SYSE.30"
---
# D-00012 — The image and the packages are built by GoReleaser from one pin file

## Decision

One release job, GoReleaser, builds the CLI for `linux` and `darwin` on
`amd64` and `arm64` with `CGO_ENABLED=0`, `-trimpath` and a commit-derived
`mod_timestamp`, publishes sha256 checksums, and builds the `full` image
for `linux/amd64` and `linux/arm64` with `dockers_v2`. The image's
Dockerfile installs Temurin 21 and runs the freshly built CLI's
`tools fetch` against the pin file embedded in it, so that the image holds
exactly what a package would fetch. The pin file is `pins.txtpb` at the
repository root, `daidalos.tools.v1.Pins`, with version, url, sha256 and
the reported identity of each tool; it is the single input of both
artefacts. Release notes list the pins.

## Why this and not the rivals

- A Dockerfile that downloads tools by its own URLs: two lists of the
  same tools, which drift.
- The classic `dockers` and `docker_manifests` blocks: deprecated since
  GoReleaser 2.12 in favour of `dockers_v2`.
- Building the image outside GoReleaser: a second release path to keep
  green.

## Consequences

- A tool upgrade is a change to one file and a run of both gates.
- TLAPS on `linux/arm64` has no upstream binary; the Dockerfile builds it
  from source there or the owner accepts an image without TLAPS on that
  platform ([[distribution-and-pinning]]).
- Signing and a Homebrew cask are available additions, not part of this
  decision.

## Evidence

- `goreleaser/goreleaser` `www/content/customization/package/dockers_v2.md`
  ("phasing out" of `dockers` in v2.12), `builds/builders/go.md`
  (reproducible builds), `package/checksum.md`; release `v2.18.3`,
  2026-10-09; fetched 2026-10-22.
- `tlaplus/tlapm` release `1.6.0-pre` assets, checked 2026-10-22:
  `x86_64-linux-gnu` and `arm64-darwin` exist, `aarch64-linux-gnu` and
  `x86_64-darwin` do not.
- apme `internal/tlamodels/pins/pins.go` at `32563c1`: fetch, hash, refuse
  a mismatch leaving nothing behind.
