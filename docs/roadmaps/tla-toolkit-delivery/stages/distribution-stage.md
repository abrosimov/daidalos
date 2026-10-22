---
note_id: 20261022216105
created: 2026-10-22
language: en
type: note
subtype: roadmap-item
retention: active
status: planned
priority: medium
roadmap: "[[plan]]"
stage_order: 4
depends_on:  - "[[check-and-judge-stage]]"
fpf_patterns:
  - "SYSE.30"
---
# Stage 05 — The image and the packages

## Objective

Every release publishes the `full` image for `linux/amd64` and
`linux/arm64`, TLAPS included, and GoReleaser packages for Linux and macOS,
both from one pin file and reporting the same results.

## Scope

In: GoReleaser configuration (binaries, checksums, `dockers_v2`, release
notes naming the pins); the image build from the pins; `dot` graphs of the
fixture directories published with the release; `tools upgrade`; `doctor`
against the image's contents. Out: Homebrew, Nix, signing.

## Inputs

[[distribution-and-pinning]],
[[the-image-and-the-packages-are-built-by-goreleaser-from-one-pin-file]],
[[doctor-checks-the-host-against-the-pins]].

## Checked by

- One fixture directory checked from the image and from the package on one
  host yields byte-equal run records.
- `doctor` in the image reports every pinned tool and every TLAPS back end.
- A tag built twice yields the same binary checksums.

## Risks

TLAPS on `linux/arm64` has no upstream binary: build from source or ship
without it there, the owner's call at entry. Image size: accepted for now;
the pins keep a `slim` image possible.

## Decision at entry

How TLAPS enters the image per platform.

## Entry work

Not yet written.
