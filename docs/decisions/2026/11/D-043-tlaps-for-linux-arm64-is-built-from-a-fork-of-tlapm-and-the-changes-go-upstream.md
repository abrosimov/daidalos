---
note_id: "20261110120000043"
created: 2026-11-10
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-043"
status: accepted
supersedes:
  - "[[D-031-tlaps-for-arm64-uses-the-upstream-back-end-versions-built-from-source]]"
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-043: TLAPS for linux/arm64 is built from a fork of tlapm whose changes are proposed upstream, and there is no fallback

## Decision

- The recipe of D-031 stands: tlapm for `linux/arm64` is built from the
  same source commit as the amd64 build, with the back-end versions upstream
  ships for amd64 — Z3 4.8.9 built from Z3's `z3-4.8.9` source, Isabelle2025
  from its `linux_arm` archive, Zenon and LS4 from tlapm's own sources.
- The recipe lives in a fork of `tlaplus/tlapm` under the owner's account,
  not in a patch of this repository. The fork carries three changes:
  an `aarch64` case in `deps/isabelle/dune.mk` that fetches
  `Isabelle2025_linux_arm.tar.gz`; an arm64 case in `deps/z3/Makefile` that
  builds Z3 4.8.9 from source, the version the amd64 case downloads; and
  `ubuntu-24.04-arm` in the matrix of
  `.github/workflows/rolling-prerelease.yml`, so that the fork's release
  workflow builds the Linux archives for both platforms the way upstream
  builds its own.
- The three changes are proposed to `tlaplus/tlapm` as a pull request.
  Until it is merged, the tlapm pin names a commit of the fork
  ([[D-030-a-rolling-upstream-build-is-pinned-by-its-build-tag-and-commit]]),
  the image build takes the tlapm archives for both Linux platforms from
  the fork's release of that commit, and that release is tlapm's mirror
  ([[D-023-tools-are-pinned-in-one-file-and-mirrored]]). After the merge
  the pin moves to an upstream commit and D-030 applies as written.
- There is no time box and no fallback. The arm64 image carries TLAPS, and
  the two-platform release ([[D-009-one-full-public-docker-image-for-amd64-and-arm64]])
  waits for it; [[OQ-003-what-the-arm64-image-ships-if-tlaps-cannot-be-built-for-it]]
  is resolved by withdrawing its premise, the time box of D-025 and D-031.

## Rationale

The owner's decision. Upstream still publishes no Linux arm64 build and no
pull request or issue asks for one (the owner's check of 2026-11-04;
confirmed on 2026-11-10, see Sources). D-031 kept the arm64 changes as a
patch applied inside this repository's image build, which would have to be
re-applied on every tlapm upgrade and could never disappear; a fork with the
matrix entry produces the arm64 archive with upstream's own build system, so
platform parity ([[INV-00010-both-platforms-carry-the-same-tool-and-back-end-versions]])
is the build's property rather than a Dockerfile's, and a pull request gives
the change a route out of this repository. The fallback options of OQ-003
each bent D-009; with no deadline
([[D-044-the-first-product-has-no-cycle-and-no-cut-order]]) none is
needed. Rivals considered: the patch of D-031 (re-applied per upgrade,
never upstreamed); waiting for upstream (nothing is in flight); publishing
amd64 first and arm64 later (option (b) of OQ-003; the owner's own machines
are arm64). What would overturn it: upstream merging the pull request,
which moves the pin and changes nothing else.

## Consequences

- D-031 is superseded; D-025, which D-031 superseded, stays buried. OQ-003
  is resolved; its frontmatter names this decision.
- [[REQ-00024-two-platforms-with-identical-tools]] reads "identical" for
  TLAPS as the same fork commit and the same back-end versions on both
  platforms; its stated exception for OQ-003 is void.
- The amd64 tlapm pin of D-030 (sha256 `e3e07321…08f0744`) names bytes
  upstream no longer serves: the `1.6.0-pre` assets were deleted and
  re-uploaded on 2026-11-10 with other digests (Sources). The first image
  build takes both Linux archives from the fork's release and records their
  digests; D-030's naming by build and commit applies to the fork's commit.
- To verify at the first image build (the owner's observation of
  2026-11-10): tlapm's `Isabelle-install` is Poly/ML with the Pure, TLA+ and
  Options heaps, without `bin/isabelle` and without a JVM. If confirmed,
  assumption A5 (bash for Isabelle) and risk R3 (`ISABELLE_HOME_USER` under
  an arbitrary uid) of [[domain-analysis]] fall away; bash stays in the
  image for `apalache-mc` ([[D-027-the-entrypoint-stays-the-parent-of-the-tool-it-starts]]).
- The spike "Z3 4.8.9 on aarch64" of
  [[D-049-the-first-product-is-delivered-in-four-stages-with-spikes-beside-them]]
  runs as the fork's first arm64 workflow run; its log is the evidence.
- The licence directory of [[REQ-00028-anyone-can-pull-it]] lists the
  licences of the fork's bundled back ends, as D-031 required.

## Sources

- The owner's decision, relayed in the owner's brief of 2026-11-10
  (Russian; rendered here in English): no fallback; TLAPS for linux/arm64
  is built from a fork of `tlaplus/tlapm` with an aarch64 case in
  `deps/isabelle/dune.mk` (`Isabelle2025_linux_arm.tar.gz`), an arm64 case
  in `deps/z3/Makefile` (Z3 4.8.9 from source, the amd64 version) and
  `ubuntu-24.04-arm` in `rolling-prerelease.yml`; then a pull request
  upstream; until merged, the image is built from the fork at a pinned
  commit and the fork's release is the mirror. The owner's check of
  2026-11-04: `1.6.0-pre` carries only `arm64-darwin` and
  `x86_64-linux-gnu`, and no pull request or issue about Linux arm64 exists.
- GitHub API `repos/tlaplus/tlapm/releases/tags/1.6.0-pre`, fetched
  2026-11-10: pre-release, target `main`, published 2026-11-10T03:25:29Z;
  assets `tlapm-1.6.0-pre-arm64-darwin.tar.gz` (sha256 `ea23d0c8…7f8df65`,
  updated 2026-11-10T03:25:28Z) and `tlapm-1.6.0-pre-x86_64-linux-gnu.tar.gz`
  (sha256 `0004e7f5…563aa4fbe`, updated 2026-11-10T03:23:33Z); no Linux
  arm64 asset.
- `tlaplus/tlapm` `deps/z3/Makefile`, `deps/isabelle/dune.mk`,
  `.github/workflows/rolling-prerelease.yml`, as read for D-031 on
  2026-10-31.
