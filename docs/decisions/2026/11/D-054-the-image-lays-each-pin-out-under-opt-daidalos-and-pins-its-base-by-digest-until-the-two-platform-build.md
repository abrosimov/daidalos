---
note_id: "20261117150000054"
created: 2026-11-17
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-054"
status: proposed
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-054: The image lays each pin out under `/opt/daidalos/<pin>/`, and pins its base image by digest in the recipe until the two-platform build

## Decision

- Every pin of `toolchain/pins.txtpb` is installed as-is under
  `/opt/daidalos/<pin name>/`: a jar as the file itself, an archive
  unpacked to its single top-level directory with a `home` link pointing at
  it. Paths in the registry (`location`) and in a pin's components (`path`)
  resolve relative to that directory. The recipe names no tool version, so
  an upgrade is a change of the pins file alone
  ([[D-023-tools-are-pinned-in-one-file-and-mirrored]]).
- The download, the sha256 check, the unpacking and the two first-build
  observations are one Go command, `supply`, driven by the pins file through
  the generated types; an archive that would unpack outside its destination,
  or to more than one top-level directory, stops the build.
- The base image is `ubuntu:24.04`, pinned by its OCI digest in the recipe,
  because tlapm's release is built on it and it ships the `bash` that
  `apalache-mc` needs
  ([[D-027-the-entrypoint-stays-the-parent-of-the-tool-it-starts]]) and the
  `ps` that tlapm runs at start-up. The Go build image is pinned the same
  way. Both are external artefacts outside the pins file, so
  [[REQ-00025-every-artefact-is-verified-by-sha256]] and
  [[INV-00008-every-external-artefact-matches-its-pinned-sha256]] are met by
  the digest in the recipe, not by the pins file, until
  [[WS-00025-the-two-platform-build]] moves the base into the pins file
  with one digest per platform.
- The pins and registry files are not copied into the image by this stream;
  the stream that first reads them inside the image
  ([[WS-00003-verifier-dispatch-with-the-documented-defaults]]) adds them.

## Rationale

The pins file is already the one authority for what the image holds; a
recipe that repeats versions or paths would drift from it. Unpacking in Go
rather than with `tar` in the recipe keeps the layout under the same
authority and lets a test refuse a hostile archive. The base image cannot
be in the pins file before WS-00025 without a per-platform digest field
being used for a single platform, and the recipe's own digest gives the
same guarantee for one platform. Rivals considered: a Debian slim base
(fails: tlapm needs `ps`, so an `apt install` would be needed at build
time, which is a second channel of unpinned bytes); listing tool paths in
the recipe (drifts from the pins). What would overturn it: the owner
wanting the base image in the pins file from the start.

## Consequences

- The first build recorded the two observations
  [[WS-00002-the-linux-amd64-image-and-the-taskfile]] asked for (Sources):
  the pinned tlapm accepts `--strict`; its `Isabelle-install` is Poly/ML
  with the `Pure`, `TLA+` and `Options` heaps, with no `bin/isabelle` and
  no JVM. Under
  [[D-043-tlaps-for-linux-arm64-is-built-from-a-fork-of-tlapm-and-the-changes-go-upstream]],
  assumption A5 and risk R3 of [[domain-analysis]] fall away.
- The tlapm pin was refreshed at the first build under
  [[D-052-stage-01-opens-and-tlapm-for-linux-amd64-is-pinned-from-upstream-until-the-forks-release-exists]]:
  upstream re-published `1.6.0-pre` on 2026-11-16, and the build refused
  the stale digest as [[SC-00002-a-wrong-digest-stops-the-image-build]]
  requires. The bundled tla2tools of that tlapm build is byte-identical to
  the image's own tla2tools pin.
- tlapm's start-up dependency on `ps` is a fact for
  [[WS-00004-process-supervision-file-ownership-and-exit-codes]] (the
  process tree tlapm inspects) and for the arm64 image of Stage 04.
- INV-00008 stays `prose` until the base image is in the pins file.

## Sources

- The build output of `docker build --no-cache --platform linux/amd64
  --progress plain` on 2026-11-17, as reported by the executing agent:
  `ArtefactVerified tlapm 1.6.0-pre linux/amd64 sha256 1fcb037a300929d4bed8539511f65073fc19762abd9cea5260fe91d0f2d617df build 43825070744 commit bf665f4d162c1ae5010ca878578cd50a810ec205`;
  `IsabelleInstall bin/isabelle: absent`; `IsabelleInstall JVM (files named
  java or libjvm.so): none`; `IsabelleInstall Poly/ML (files named poly):
  poly/poly`; `IsabelleInstall heaps: heaps/Options (876877 bytes),
  heaps/Pure (24948561 bytes), heaps/TLA+ (9479742 bytes)`;
  `TlapmAcceptsStrict: tlapm --strict --version exited 0, printing: bf665f4`.
- The same agent's build on `debian:trixie-slim`, 2026-11-17: tlapm failed
  at start-up with `/bin/sh: 1: ps: not found` followed by
  `Fatal error: exception End_of_file` in `Tlapm_lib__System.ps_cmd`.
- GitHub API `repos/tlaplus/tlapm/git/ref/tags/1.6.0-pre`, read 2026-11-17
  by the agent: commit `bf665f4d162c1ae5010ca878578cd50a810ec205`; the
  "Rolling Pre-release" workflow run `43825070744` for that commit.
- `task test` and `task image:test` on 2026-11-17: the unit tests of
  `internal/pins` and `internal/supply` pass; SC-00002 and SC-00003 pass
  against the built image, with TLAPS reporting `All 6 obligations proved`
  under `--network none`.
