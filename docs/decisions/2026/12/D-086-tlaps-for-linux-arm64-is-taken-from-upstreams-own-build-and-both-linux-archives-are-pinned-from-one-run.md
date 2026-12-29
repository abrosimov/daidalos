---
note_id: "20261229180000086"
created: 2026-12-29
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-086"
status: proposed
supersedes:
  - "[[D-043-tlaps-for-linux-arm64-is-built-from-a-fork-of-tlapm-and-the-changes-go-upstream]]"
  - "[[D-052-stage-01-opens-and-tlapm-for-linux-amd64-is-pinned-from-upstream-until-the-forks-release-exists]]"
superseded_by: []
anchored_by:
  - "component-digest-per-platform"
authorship: agent
assistant: claude-opus-5-5
---
# D-086: TLAPS for linux/arm64 is taken from upstream's own build, and both Linux archives are pinned from one run

## Decision

- The tlapm pin takes both Linux archives from upstream's rolling
  pre-release `1.6.0-pre`, `tlapm-1.6.0-pre-x86_64-linux-gnu.tar.gz` and
  `tlapm-1.6.0-pre-aarch64-linux-gnu.tar.gz`, in every stage, by source
  commit and sha256 under
  [[D-030-a-rolling-upstream-build-is-pinned-by-its-build-tag-and-commit]].
- Both Linux archives are pinned from one run of upstream's
  `rolling-prerelease` workflow. The pin's build id is that run and its build
  commit the run's head commit, so the build fields and the banner hold for
  both platforms ([[REQ-00024-two-platforms-with-identical-tools]]). A
  re-pin moves both platforms together; the pin never names archives of two
  runs.
- The fork of
  [[D-043-tlaps-for-linux-arm64-is-built-from-a-fork-of-tlapm-and-the-changes-go-upstream]]
  is not made and no pull request is opened upstream. This decision
  supersedes D-043.
- This decision also supersedes
  [[D-052-stage-01-opens-and-tlapm-for-linux-amd64-is-pinned-from-upstream-until-the-forks-release-exists]],
  whose clause making the fork's release the source of both Linux archives
  at [[stage-04-the-release]] it replaces. One of its rules changes and one
  stays. D-052 refreshed a rolling pin whose bytes upstream had moved only
  until the mirror existed; this decision widens that condition, because the
  mirror now exists and upstream keeps replacing its rolling builds: a pin on
  a rolling build whose bytes upstream no longer serves and the mirror does
  not hold is refreshed to the build upstream serves at the time of pinning,
  whether or not a mirror exists. The rule that stays is restated: the pins
  file of
  [[WS-00001-pins-and-library-registry-schemas-with-the-first-pins]] is the
  authority for every pin. The two landed texts it deferred to Stage 04,
  the fork in the entry work of [[stage-01-the-wrapper]] and the fork commit
  in the third "Done when" item of WS-00001, are void. What it enacted on
  2026-11-15, the opening of Stage 01 and the acceptance of seven decisions,
  stays recorded in those notes' frontmatter; the name `daidalos` stays with
  [[D-050-the-repository-is-called-daidalos]].
- A component bundled inside a pin's artefact whose file differs between the
  platforms' archives carries one sha256 per platform, under the key
  `<PIN>_COMPONENT_<PART>_FILE_SHA256_<os>_<arch>` of `pins.env`, apart from
  the `_SHA256_<os>_<arch>` of a component's own download
  ([[D-078-quint-is-carried-for-safety-and-liveness-is-checked-only-by-tlc-on-the-generated-module]]).
  Such a component has a digest for every platform the pin has an artefact
  for and for no other; a file the same on every platform keeps the one
  `_SHA256`. The pins file is refused otherwise, and the image's pin check
  compares the digest of the platform it runs on.
- [[INV-00010-both-platforms-carry-the-same-tool-and-back-end-versions]] is
  read against upstream's run: the same tool and back-end versions on both
  platforms, from one commit, with platform-specific bytes.

## Why upstream's build

D-043 rests on upstream publishing no Linux arm64 build. That no longer
holds: upstream's release workflow builds the Linux archive on
`ubuntu-24.04-arm` as well, its Isabelle build fetches the `linux_arm`
archive for `aarch64`, and its Z3 build downloads an arm64 Z3. Those are the
three changes D-043 gave the fork, made upstream in upstream's own form.
Back-end parity no longer needs Z3 4.8.9 built from source: upstream bundles
Z3 5.4.1 on both platforms. Rivals: keep the fork (it would rebuild what
upstream publishes and wait on a pull request with nothing left to propose);
wait for a tagged upstream release (no date; the amd64 pin is a rolling
build already). The proposal was first written as D-083 and withdrawn on
2026-12-19 when the owner moved arm64 TLAPS to a change of its own; this
note restates it against the build of 2026-12-29.

## Consequences

- On acceptance, D-043 and D-052 each take `status: superseded`,
  `superseded_by` naming this note and `retention: buried`, and move below
  `graveyard/decisions/2026/11/`. A decision is replaced, never edited, so
  D-052's lapsed clause cannot be cut from it alone.
- [[WS-00022-spike-z3-4-8-9-on-aarch64]] and
  [[SC-00041-the-fork-builds-z3-4-8-9-for-linux-arm64]] lose their object:
  no fork is built and Z3 4.8.9 is not needed. The patch under
  `spikes/ws-00022/` is read by nothing.
- Of [[WS-00023-tlaps-for-linux-arm64-from-the-fork]], the fork's release
  and the pull request upstream fall away; the tlapm pins for both
  platforms and [[SC-00042-the-template-proof-is-proved-alike-on-both-platforms]]
  stay its work, and SC-00042 has not been run on images built from the pin.
- The row M4 of
  [[D-049-the-first-product-is-delivered-in-four-stages-with-spikes-beside-them]]
  names TLAPS for arm64 from the fork; its delivery is upstream's archive
  instead.
- `pins.env` describes the new key; `internal/pins` reads and validates it;
  the pin check of `internal/execution`, the tools report and the fixture
  capture index take a component's digest for the platform. `cmd/checkpins`
  refuses a pins file whose per-platform component digests are incomplete,
  because it refuses every pins file that does not parse.
- Both archives are mirrored under their upstream file names in the mirror
  release, as `supply mirror` prepares them; the amd64 asset there is
  replaced. Until the owner uploads them, a `linux/amd64` build is refused
  at the mirror, which serves the earlier bytes, and a `linux/arm64` build
  reads upstream, since the mirror answers 404.
- The release workflow no longer expects the `linux/arm64` build to fail.
- [[OQ-003-what-the-arm64-image-ships-if-tlaps-cannot-be-built-for-it]]
  stays resolved; the arm64 image carries TLAPS.

## Evidence

- The owner's decision, relayed in the coordinator's brief of 2026-12-29
  (Russian; rendered here in English): TLAPS for linux/arm64 comes from the
  upstream build, not from a fork; re-pin both platforms from one upstream
  build. The owner's decision of 2026-12-19 that arm64 TLAPS comes in a
  change of its own: commit `e44747e` of this repository, which withdrew
  D-083.
- The withdrawn D-083: `git show
  e44747e^:docs/decisions/2026/12/D-083-tlaps-for-linux-arm64-is-taken-from-upstreams-own-release-and-the-fork-is-not-made.md`.
- GitHub API, read 2026-12-29: release `1.6.0-pre` of `tlaplus/tlapm`,
  pre-release, target `main`, published 2026-12-29T07:23:24Z; assets
  `tlapm-1.6.0-pre-aarch64-linux-gnu.tar.gz` (59772547 bytes, sha256
  `ebefae40bbfc7f322ea1991478336e62b62c2f95206b09033062328804ebb7af`,
  updated 2026-12-29T07:15:17Z),
  `tlapm-1.6.0-pre-x86_64-linux-gnu.tar.gz` (58464612 bytes, sha256
  `0054c2791f2821bb7fab3707642a1939f4f4364687be174838cdc144edb633bb`,
  updated 2026-12-29T07:18:21Z) and
  `tlapm-1.6.0-pre-arm64-darwin.tar.gz`. The tag `1.6.0-pre` names commit
  `7f1d135690205487eeeead1c26f71be25bc72eaa`; run `52470453290` of
  `rolling-prerelease.yml` has that head commit, and its jobs
  `publish (ubuntu-24.04)` and `publish (ubuntu-24.04-arm)` succeeded.
- `tlaplus/tlapm` at `7f1d135`, read 2026-12-29: the matrix of
  `.github/workflows/rolling-prerelease.yml` is `[ubuntu-24.04,
  ubuntu-24.04-arm, macos-latest]`; `deps/z3/Makefile` sets `Z3_VERS=5.4.1`
  with the arm64 case `z3-${Z3_VERS}-arm64-glibc-2.38`;
  `deps/isabelle/dune.mk` sets `ISABELLE_VSN=Isabelle2025` and takes
  `_linux_arm.tar.gz` for `aarch64`; `deps/ls4/Makefile` sets `LS4_VERS=1.0`;
  `deps/zenon/Makefile` builds zenon from `deps/zenon/zenon-src`. Commits
  `f2f4cf7` "Add Linux ARM64 CI and release builds" and `6e134ab` "Upgrade
  bundled Z3 to 5.4.1", both 2026-11-30.
- Both archives downloaded on 2026-12-29 with `gh release download`; their
  sha256 equal the API's digests. Every executable checked in the arm64
  archive is aarch64. On the pinned `ubuntu:26.04` base image, outside the
  daidalos image, network disabled: `tlapm --version` printed `7f1d135` for
  both archives; `z3 --version` printed `Z3 version 5.4.1 - 64 bit - build
  hashcode 145c0c51570a357cc558ce898ce77573ba9d4fbf`; `zenon -v` printed
  `zenon version 0.8.4`. Both `polyml.pc` files name Poly/ML 5.9.1 from
  `90c0dbb2514e`, both GMP libraries carry `6.1.2`, both Isabelle-installs
  name `Isabelle2025` and hold the Pure, TLA+ and Options heaps. Every ELF
  file in each extracted archive was scanned for `GLIBC_2.<n>` symbol
  version strings: the highest in either archive is `GLIBC_2.38`, named by
  ptl_to_trp, z3 and zenon.
- Component digests differ between the archives for z3, Poly/ML, GMP,
  zenon, ls4 and ptl_to_trp; tlapm's `tla2tools.jar` (manifest version
  `2.0 2026-12-27`, revision `52a6ba2`) and `CommunityModules.jar` are the
  same bytes in both. The amd64 back ends equal those of the build pinned
  on 2026-12-20.
- Not SC-00042: no image was built from the pin. Outside the image, on the
  pinned base image, `tlapm --strict --cleanfp Counter_proof.tla` on the
  template printed `[INFO]: All 35 obligations proved.` and exited 0 with
  each archive: the arm64 one natively on an arm64 host, the amd64 one
  under emulation.
