---
note_id: "20261031150000125"
created: 2026-10-31
language: en
type: meta
subtype: decision
retention: buried
aliases:
  - "D-025"
status: superseded
supersedes: []
superseded_by:
  - "[[D-031-tlaps-for-arm64-uses-the-upstream-back-end-versions-built-from-source]]"
authorship: agent
assistant: claude-fable-5-1
---
# D-025: TLAPS for linux/arm64 is built from source in the image build, with arm64 back ends

## Decision

- The `linux/arm64` image builds tlapm from the source of the pinned
  `1.6.0-pre` build, natively on an arm64 runner, with arm64 back ends:
  Isabelle2025's `linux_arm` archive, an arm64 Z3 build, and Zenon and LS4
  from tlapm's own sources.
- The result is archived as a release artefact of this repository and pinned
  by its sha256, so later image builds reuse it rather than rebuild it.
- The work is time-boxed to the first half of the cycle; past it, the
  fallback of [[OQ-003-what-the-arm64-image-ships-if-tlaps-cannot-be-built-for-it]]
  applies.

## Rationale

Upstream publishes TLAPS for `x86_64-linux-gnu` and `arm64-darwin` only, and
its back-end recipe downloads Z3 4.8.9 for x86-64; the pieces for arm64 exist
(Isabelle2025 ships `Isabelle2025_linux_arm.tar.gz`, Z3 5.3.3 ships
`arm64-glibc-2.38` builds, tlapm is OCaml). The owner decided one full image
on both platforms
([[D-009-one-full-public-docker-image-for-amd64-and-arm64]]). Rivals
considered: run the x86-64 TLAPS under emulation inside the arm64 image (not
possible without the host's binfmt support, which a user's Docker may lack);
leave TLAPS out on arm64 (contradicts the owner's decision; held for OQ-003).
The risk is real: tlapm's own release workflow retries its build up to five
times, and a different Z3 than upstream's may change which obligations the
SMT back end proves. What would overturn it: upstream publishing a Linux
arm64 build, which the pins would then take.

## Consequences

- The arm64 smoke suite proves a small theorem with each back end.
- [[REQ-00024-two-platforms-with-identical-tools]] treats "identical" for
  TLAPS as the same tlapm source and back-end versions, not the same bytes.

## Sources

- GitHub releases API, 2026-10-31: `tlaplus/tlapm` `1.6.0-pre`,
  `Z3Prover/z3` `z3-5.3.3`.
- `tlaplus/tlapm` `DEVELOPING.md`, `deps/z3/Makefile`,
  `deps/isabelle/dune.mk`, `.github/workflows/rolling-prerelease.yml`,
  fetched 2026-10-31.
- <https://isabelle.in.tum.de/website-Isabelle2025/dist/>, fetched
  2026-10-31.
