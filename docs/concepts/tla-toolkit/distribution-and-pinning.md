---
note_id: 20261022215006
created: 2026-10-22
language: en
type: note
subtype: concept-detail
retention: active
concept: "[[tla-toolkit]]"
status: wip
authorship: agent
assistant: claude
source_refs: []
fpf_patterns:
  - "SYSE.30"
---
# Distribution and pinning

This note settles how the image and the packages are built, versioned and
published, how tool versions are pinned and upgraded, and what `doctor`
checks. The shape of the distribution is **Agreed**
([[a-full-image-and-goreleaser-packages-with-a-doctor-command]]); the
build and the pin file are a **Proposal** decided in
[[the-image-and-the-packages-are-built-by-goreleaser-from-one-pin-file]]
and [[doctor-checks-the-host-against-the-pins]].

## The pin file

`pins.txtpb`, `daidalos.tools.v1.Pins`: one entry per tool with `version`,
`url`, `sha256`, and the identity the tool reports (`banner` for TLC,
`calver` for a rolling tla2tools build, `commit` for a tlapm pre-release),
plus the Java version required. apme's four fields are the base; nomos's
calver is added because the `v1.8.0` asset is republished under one tag
and a digest alone says only that the bytes changed, not what they are
now. The repository carries a default pin file embedded in the binary; a
directory may carry its own, and `pins` in the manifest names which.

Pinned today, from the sources read: tla2tools `v1.7.4` (the latest fixed
release; `v1.8.0` is rolling, and nomos needs it), Community Modules
`202610131629` (`CommunityModules-deps.jar`), Apalache `v0.62.4` (Java 21
at least, 25 recommended, 4 GB heap), tlapm `1.6.0-pre` (rolling; `tlapm
--version` prints the commit).

## The image

One `full` image, `linux/amd64` and `linux/arm64`, built by GoReleaser's
`dockers_v2` with `buildx`, from a Dockerfile that installs Temurin 21,
copies the daidalos binary and runs `daidalos tools fetch` against the
embedded pin file at build time, so that the image holds exactly the bytes
a package would fetch. The image tag is the daidalos version; the release
notes list the pins. TLAPS is the one tool without an upstream
`linux/arm64` binary: the published assets are `x86_64-linux-gnu` and
`arm64-darwin` only, so the `arm64` image either builds tlapm and its
back ends from source with OCaml and dune, or ships without TLAPS on that
platform and says so in `doctor`. The owner decides at the entry of
[[distribution-stage]]; the plan recommends building from source, because
a `full` image that is not full on one platform defeats its name.

## The packages

GoReleaser builds the CLI for `linux` and `darwin`, `amd64` and `arm64`,
with `CGO_ENABLED=0`, `-trimpath`, `mod_timestamp` from the commit and
`ldflags` carrying version and commit, so that a tag builds the same bytes
twice; sha256 checksums are published with the release. Signing with
cosign is available in GoReleaser and not asked for; it is a one-line
addition when wanted. A Homebrew cask is likewise not asked for.

The CLI fetches tools on first use into the directory's cache or a
user-level cache, verifies each by sha256 before use and refuses a
mismatch leaving nothing behind, as apme's runner does; a tool already
present with the right digest is reused. Apalache (192 MB) and tlapm
(47 MB) are fetched only when a check needs them.

## Versioning and upgrades

daidalos is versioned by semantic tags, `v0.x` until the owner declares a
`v1`, as go-kdl2 does. The manifest schema has its own protobuf package
version; a breaking change to it is a new package, not a new tag. A tool
upgrade is `tools upgrade <tool> <version>`: it downloads the new asset,
records version, url, sha256 and the reported identity into the pin file,
and nothing else; the gates of apme and nomos are the test of the upgrade,
run before the pin lands. Renovate may open the pull request for a new
upstream tag, as devbox-setup does for its own tools, and must never
automerge it: a tool and the results it produces are one contract.

## What doctor checks

- Java: present, version at least what the pins require, `JAVA_HOME` or
  `PATH`.
- Each pinned tool: present in the cache or on the host, sha256 matches,
  the reported identity (banner, calver, commit) matches the pin.
- TLAPS back ends: `tlapm --config` lists what is bundled; each of Z3,
  Zenon, Isabelle and LS4 found or missing.
- The host: cores, memory against Apalache's 4 GB heap, free disk for the
  cache, a writable temporary directory.
- The directory, when one is given: the manifest validates, every tool its
  checks need is present.

Exit 1 when a tool the directory needs is missing or mismatched; a report
in any case.

## Evidence

- apme `tla-models/pins.txtpb` and `internal/tlamodels/pins/pins.go` at
  `32563c1`; nomos `tla/tla2tools.env` and `tla/scripts/setup.sh` at
  `73ce4f8`; devbox-setup `roles/devbox/defaults/main/packages.yml` lines
  234–253.
- `tlaplus/tlapm` release `1.6.0-pre` assets and `Makefile`, `DEVELOPING.md`,
  `src/params.ml`, fetched 2026-10-22: two binary platforms, OCaml build,
  `--strict` exit codes.
- `apalache-mc/apalache` `docs/src/apalache/installation/jvm.md`,
  `installation/index.md`, `running.md`, `CHANGES.md` 0.62.0, fetched
  2026-10-22.
- `goreleaser/goreleaser` `www/content/customization/builds/builders/go.md`,
  `package/dockers_v2.md`, `package/checksum.md`, `sign/sign.md`,
  `ci/actions.md`; release `v2.18.3`; `goreleaser-action` `v7.3.0`,
  fetched 2026-10-22.
- `tlaplus/CommunityModules` releases (`202610131629`) and README, fetched
  2026-10-22.
