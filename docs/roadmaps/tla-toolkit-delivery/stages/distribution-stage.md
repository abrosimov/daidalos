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

At the end of this stage every release of daidalos publishes one public
`full` image for `linux/amd64` and `linux/arm64` with every tool inside,
TLAPS included, and GoReleaser packages for Linux and macOS whose CLI
fetches the pinned tools itself; both are built from the one pin file and
report the same results.

## Scope

In:

- GoReleaser configuration: binaries, checksums, the image and its
  manifest list, the release notes naming the pins
- the image build that installs exactly what the pin file names
- the release job that publishes `dot` graphs of the fixture directories
- the pin upgrade command and its record of digest and calver
- `doctor` completed against the image's contents

Out:

- Homebrew taps, Nix, signing beyond checksums: not asked

## Deliverable

A tagged release with image, packages, checksums and notes.

## Inputs from the concept

[[distribution-and-pinning]];
[[the-image-and-the-packages-are-built-by-goreleaser-from-one-pin-file]];
[[doctor-checks-the-host-against-the-pins]].

## Ordering

Waits on the check stage. May run beside the performance stage. The
migration waits on it.

## How the result is checked

- The same fixture directory checked from the image and from the package on
  the same host yields byte-equal run records.
- `doctor` inside the image reports every pinned tool present with its
  digest and every TLAPS back end found.
- A release built twice from the same tag yields the same checksums for
  the binaries.

## What it risks

- TLAPS and its back ends do not install on `linux/arm64` from upstream
  releases. Mitigation: the image builds them from source for that
  platform or ships without them there and says so in `doctor`; the owner
  decides at entry.
- The image grows past what a hosted runner pulls in reasonable time.
  Accepted by the owner for now; the pin file keeps a `slim` image possible
  later.

## Entry work

Not yet written. At entry: the decision on how TLAPS enters the image per
platform, and the acceptance criteria above made exact.

## Completion evidence at roadmap level

A release that passes the three checks; the owner has the word.

## Evidence

- Owner's task statement of 2026-10-22, § "Distribution".
