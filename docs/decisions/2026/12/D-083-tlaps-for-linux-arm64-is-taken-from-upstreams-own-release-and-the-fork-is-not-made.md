---
note_id: "20261207160000083"
created: 2026-12-07
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-083"
status: proposed
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-opus-5-5
---
# D-083: TLAPS for linux/arm64 is taken from upstream's own release, and the fork is not made

## Decision

- The tlapm pin takes its `linux/arm64` archive from upstream's `1.6.0-pre`
  rolling pre-release, `tlapm-1.6.0-pre-aarch64-linux-gnu.tar.gz`, as it
  takes the `linux/amd64` one, under
  [[D-052-stage-01-opens-and-tlapm-for-linux-amd64-is-pinned-from-upstream-until-the-forks-release-exists]]
  and [[D-030-a-rolling-upstream-build-is-pinned-by-its-build-tag-and-commit]].
- Both platforms' archives are pinned from one upstream build, so that the
  pin's build commit and banner hold for both
  ([[REQ-00024-two-platforms-with-identical-tools]]). On acceptance both are
  re-pinned from the one pair upstream serves then, and both archives are
  uploaded to the mirror.
- The fork of
  [[D-043-tlaps-for-linux-arm64-is-built-from-a-fork-of-tlapm-and-the-changes-go-upstream]]
  is not made and no pull request is opened.
- The pins file records the digest of each bundled component per platform
  where the two platforms' files differ.
- Condition: this decision is not to be accepted before
  [[SC-00042-the-template-proof-is-proved-alike-on-both-platforms]] has been
  run on a `linux/arm64` image built from the pin. It has not been run (see
  Evidence).

## Rationale

D-043 rests on upstream publishing no Linux arm64 build. That no longer
holds: since commit `f2f4cf7` upstream's release workflow builds the Linux
archive on `ubuntu-24.04-arm` as well, its Isabelle build fetches the
`linux_arm` archive for `aarch64`, and its Z3 build downloads an arm64 Z3
binary. Those are the three changes D-043 gave the fork, made upstream in
upstream's own form. Back-end parity no longer needs Z3 4.8.9 built from
source: upstream moved both platforms to Z3 5.4.1 in commit `6e134ab`, and
the amd64 pin already carries it. Rivals: keep the fork (it would rebuild
what upstream now publishes and wait on a pull request with nothing left to
propose); wait for a tagged upstream release (no date; the amd64 pin is a
rolling build already).

## Consequences

- If accepted: D-043 is superseded and buried; WS-00023 is superseded by a
  workstream that pins both platforms from one upstream build, records
  per-platform component digests and runs SC-00042;
  [[INV-00010-both-platforms-carry-the-same-tool-and-back-end-versions]]
  is read against upstream's build rather than the fork's.
- The pins file schema has one `_SHA256` per bundled component. The image's
  pin check (`internal/execution/pins.go`) compares it on the platform it
  runs on, so a TLAPS run on `linux/arm64` is refused with
  `InvocationRefused pin mismatch` until the schema carries per-platform
  digests. A key form is needed that does not clash with a component's own
  download (`_SHA256_<os>_<arch>` of
  [[D-078-quint-is-carried-for-safety-and-liveness-is-checked-only-by-tlc-on-the-generated-module]]).
- The amd64 bytes pinned on 2026-12-03 are no longer served; upstream
  replaced both Linux archives on 2026-12-05, and again on 2026-12-18 from
  commit `342a744`, as the coordinator's brief of that day reports; the
  pins were not moved to that pair, because its build id, full commit and
  component digests were not read in this session.
- The row M4 of
  [[D-049-the-first-product-is-delivered-in-four-stages-with-spikes-beside-them]]
  names TLAPS for arm64 from the fork; if accepted, that delivery is
  upstream's archive instead.

## Evidence

- Downloaded on 2026-12-07 from
  `https://github.com/tlaplus/tlapm/releases/download/1.6.0-pre/`:
  `tlapm-1.6.0-pre-aarch64-linux-gnu.tar.gz`, sha256
  `a26ea8c17915ea535a1c4687c9b6e0912be1be04be86af749481821dfed05baa`,
  Last-Modified 2026-12-05T16:29:48Z; and
  `tlapm-1.6.0-pre-x86_64-linux-gnu.tar.gz`, sha256
  `9483aa49a31973412c742c7a5db6797c6aede77fef1ddf30bdb8e7f6aba1b16a`,
  Last-Modified 2026-12-05T16:30:38Z, where pins.env records
  `48bf9616…14e1314`. The GitHub API answered 403 to the session, so the
  workflow run and the release's stated digests were not read.
- Both archives' `tlapm` binaries contain the short hash `290e5f0`
  (`tlaplus/tlapm` commit of 2026-12-05) and neither contains `f2f4cf7` or
  `f075721`. Every ELF file in the arm64 archive is aarch64; its Z3 reports
  `5.4.1.0 145c0c5…`, its Poly/ML `5.9.1`, its `ISABELLE_IDENTIFIER`
  `Isabelle2025`, with Pure, TLA+ and Options heaps; the highest glibc
  symbol version its tlapm, Z3 and Poly/ML need is `GLIBC_2.38`.
- Component digests differ between the two archives for z3, poly, libgmp,
  zenon, ls4 and ptl_to_trp; tla2tools.jar (`05d74114…bb32f63e`, not the
  pinned `71c10e61…19aae7`) and CommunityModules.jar are identical.
- `tlaplus/tlapm` at `290e5f0`, read 2026-12-07:
  `.github/workflows/rolling-prerelease.yml` matrix
  `[ubuntu-24.04, ubuntu-24.04-arm, macos-latest]`; `deps/z3/Makefile`
  arm64 case `z3-${Z3_VERS}-arm64-glibc-2.38`; `deps/isabelle/dune.mk`
  `aarch64` case `_linux_arm.tar.gz`; commits `6e134ab` "Upgrade bundled Z3
  to 5.4.1" and `f2f4cf7` "Add Linux ARM64 CI and release builds", both
  2026-11-30.
- Not run: no `linux/arm64` image was built and no arm64 binary was
  executed. Registering an arm64 binfmt handler (`tonistiigi/binfmt`, then
  `qemu-user-static`) was refused by the session's permission classifier.
- For contrast only, on linux/amd64 outside the image: the x86_64 archive of
  the same commit, `tlapm --strict --cleanfp Counter_proof.tla` on the
  template, printed `[INFO]: All 35 obligations proved.` in 0.66 s.
