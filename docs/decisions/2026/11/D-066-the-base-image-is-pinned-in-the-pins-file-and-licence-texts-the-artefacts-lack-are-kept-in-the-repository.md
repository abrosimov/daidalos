---
note_id: "20261121100000066"
created: 2026-11-21
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-066"
status: proposed
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-066: The base image is pinned in the pins file, and licence texts the artefacts lack are kept in the repository

## Decision

- `toolchain/pins.txtpb` gains `base_image`: the base image's name, its
  index digest and one manifest digest per platform; the recipe takes the
  base through a build argument that `supply build-args` derives from the
  pins, so the Dockerfile names no image and no version. This completes
  what [[D-054-the-image-lays-each-pin-out-under-opt-daidalos-and-pins-its-base-by-digest-until-the-two-platform-build]]
  deferred; every external byte of the image, base included, is now named
  by the pins, and
  [[INV-00008-every-external-artefact-matches-its-pinned-sha256]] is
  tested on the built image and moves to `checked`. The Go build image
  stays pinned by digest in the recipe: it runs on the build platform only
  and nothing of it enters the image but binaries built from this
  repository.
- The image carries `/opt/daidalos/licenses/<pin>/[<component>/]<file>`
  with the licence text of every pin and component, and
  `licenses/daidalos/{LICENSE,NOTICE}` for this repository
  ([[REQ-00028-anyone-can-pull-it]], [[D-042-the-licence-is-apache-2-0]]).
  A text the artefact ships is copied from inside it (a file, a directory
  or a jar member, named per pin in the pins file); a text the artefact
  does not ship is kept in the repository under `toolchain/licences/` with
  its source URL in the pins comments, so that the build opens no second
  network channel. tlapm's bundled parts gain `polyml` and `gmp` as
  components, so their licences have a home.
- Image labels: the OCI `version`, `revision`, `source`, `licenses`,
  `base.name` and `base.digest`, and `io.daidalos.tool.<pin>.version` per
  pin, all derived from the pins and the commit at build; no `created`
  label, so a rebuild is byte-identical in its labels
  ([[D-026-the-image-is-published-to-ghcr-with-immutable-version-tags]]).
- The release workflow builds each platform natively (`ubuntu-latest`,
  `ubuntu-24.04-arm`), runs the tests on amd64, merges the two images into
  one manifest through a local registry and exports it; it pushes nothing
  ([[WS-00027-publication-to-ghcr-as-0-1-0]] adds publication). Every
  action is pinned by commit.
- `linux/arm64` is pinned for the JDK (`aarch64` Temurin archive, verified
  by download), tla2tools, Apalache and Community Modules (platform-
  independent, repeated per platform) and the base image; no arm64 tlapm
  artefact exists until the fork's release
  ([[WS-00023-tlaps-for-linux-arm64-from-the-fork]]), so `supply install
  --platform linux/arm64` stops with `ArtefactMissing tlapm`, naming every
  missing pin before downloading anything, and the arm64 job fails there.

## Rationale

A base image outside the pins was the one external byte the pins did not
name; a separate `base_image` message keeps it out of the per-pin loops
that install, mirror and report tools, since Docker pulls it itself.
Keeping missing licence texts in the repository pins them as surely as
the artefacts. Rivals considered: the base as a `Pin` with an `Artefact`
(every consumer of pins would have to skip it); fetching licence texts at
build time by URL and digest (one more channel to mirror). What would
overturn it: an upstream that starts shipping the missing texts, which
then replace the kept copies.

## Consequences

- [[SC-00044-both-platform-images-report-the-same-tool-versions]] has its
  comparison written over two `tools --json` reports and its image test
  skipped until an arm64 image exists; the test moves with WS-00023.
- Component digests are one per pin, so TLAPS on arm64 would be refused
  with exit 65 until WS-00023 adds per-platform component digests as a
  backward-compatible field; `libsha1.so` of Isabelle has no licence text
  yet (its source answered HTTP 500).
- The mirror upload of [[WS-00024-the-mirror-of-pinned-artefacts]] gains
  the arm64 JDK archive, which `supply mirror` already lists.
- Three workflow behaviours wait for the first run once Actions are
  enabled: `imagetools create` against the local registry, `skopeo` on
  the runner, `docker load` of the arm64 archive on amd64.
- The GMP texts and Isabelle's copyright come from secondary sources (the
  FSF texts of the pinned Ubuntu, the GitHub mirror of Isabelle) and may be
  compared with the originals when convenient.

## Sources

- The executing agent's runs of 2026-11-21: `task test`, `go vet`,
  `golangci-lint run` with and without the `image` tag, `task
  txtpb:check` and `actionlint` clean; `task image:build
  IMAGE=daidalos:ws-00025` succeeding with the labels listed in the pull
  request; `task image:test` passing 58 image tests in 494 s with SC-00044
  skipped; `task image:build PLATFORM=linux/arm64` stopping at
  `ArtefactMissing tlapm 1.6.0-pre linux/arm64`; the arm64 JDK verified as
  `ArtefactVerified jdk 25.0.5+8 linux/arm64 sha256 bb5b2ded…`.
- `docker buildx imagetools inspect ubuntu:24.04@sha256:73b99939…` for
  the per-platform manifest digests; the licence sources named per file in
  the pins comments.
