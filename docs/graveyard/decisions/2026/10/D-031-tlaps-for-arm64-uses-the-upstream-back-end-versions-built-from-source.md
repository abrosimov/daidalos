---
note_id: "20261031180300031"
created: 2026-10-31
language: en
type: meta
subtype: decision
retention: buried
aliases:
  - "D-031"
status: superseded
supersedes:
  - "[[D-025-tlaps-for-arm64-is-built-from-source]]"
superseded_by:
  - "[[D-043-tlaps-for-linux-arm64-is-built-from-a-fork-of-tlapm-and-the-changes-go-upstream]]"
authorship: agent
assistant: claude-fable-5-1
---
# D-031: TLAPS for linux/arm64 is built from source with the back-end versions upstream ships for amd64

## Decision

- The `linux/arm64` image builds tlapm, natively on an arm64 runner, from the
  source commit named by the amd64 pin
  ([[D-030-a-rolling-upstream-build-is-pinned-by-its-build-tag-and-commit]]).
- Its back ends have the versions the amd64 archive carries: Z3 4.8.9 built
  from Z3's `z3-4.8.9` source; Isabelle2025 from its `linux_arm` archive,
  stripped as tlapm's recipe strips the Linux one, with the TLA+ heap built
  on arm64; Zenon and LS4 from tlapm's sources. The change to tlapm's
  `deps/isabelle/dune.mk` and `deps/z3/Makefile` this needs is kept as a
  patch in this repository and applied in the build stage.
- The result is archived as a release artefact of this repository and
  pinned by its sha256; later builds reuse it.
- The time box and the fallback of D-025 stand: past the first half of the
  cycle, [[OQ-003-what-the-arm64-image-ships-if-tlaps-cannot-be-built-for-it]]
  applies. The probe that decides it builds Z3 4.8.9 and the Isabelle heap
  first, because they are the parts with no upstream precedent.

## Rationale

D-025 left the arm64 Z3 open and cited Z3 5.3.3's arm64 build, while
[[REQ-00024-two-platforms-with-identical-tools]] requires the same back-end
versions on both platforms. Upstream's tlapm downloads Z3 4.8.9 for x86-64
only, also for its `arm64-darwin` archive; Z3 5.3.3 is six years newer and
its SMT behaviour differs, so an obligation could be proved on one platform
and not the other, and its arm64 binary needs glibc 2.38, which excludes a
Debian 12 base. Building 4.8.9 from source keeps one solver version on both
platforms. tlapm's Isabelle recipe has cases for Linux, macOS and Cygwin
only, so a Linux arm case has to be added. Rivals considered: Z3 5.3.3 on
arm64 only (breaks parity); Z3 5.3.3 on both platforms (parity, but departs
from the back end upstream builds and tests tlapm against); emulating the
x86-64 TLAPS (needs the host's binfmt support, as D-025 found). What would
overturn it: Z3 4.8.9 not building on aarch64 within the time box, which
sends the choice to OQ-003, or upstream publishing a Linux arm64 build.

## Consequences

- The arm64 smoke suite proves a small theorem with each back end and
  compares the obligations proved with amd64's.
- The base image needs bash and a writable Isabelle home
  ([[D-027-the-entrypoint-stays-the-parent-of-the-tool-it-starts]]).
- The licences of Z3, Isabelle's retained components (Poly/ML among them),
  Zenon and LS4 ship with the image
  ([[REQ-00028-anyone-can-pull-it]]).
- D-025 is superseded; its frontmatter names this decision.

## Sources

- `tlaplus/tlapm` main, fetched 2026-10-31: `deps/z3/Makefile` (`Z3_VERS=4.8.9`;
  `x64-ubuntu-16.04`, `x64-osx-10.14.6`, `x86-win`), `deps/isabelle/dune.mk`
  (Isabelle2025 for Linux, macOS, Cygwin), `.github/workflows/rolling-prerelease.yml`
  (`ubuntu-latest`, `macos-latest`; five build attempts).
- Z3 releases, GitHub API, fetched 2026-10-31: `z3-5.3.3` (2026-10-29),
  `z3-5.3.3-arm64-glibc-2.38.zip`.
- <https://isabelle.in.tum.de/website-Isabelle2025/dist/>, as read by the
  specification ([[product-specification-research]]).
