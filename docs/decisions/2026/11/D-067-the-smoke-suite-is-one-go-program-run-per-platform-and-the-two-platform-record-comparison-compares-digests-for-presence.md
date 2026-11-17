---
note_id: "20261121140000067"
created: 2026-11-21
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-067"
status: proposed
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-067: The smoke suite is one Go program run per platform, and the two-platform record comparison compares artefact digests for presence

## Decision

- The smoke suite of [[WS-00026-the-smoke-suite]] is the program
  `cmd/smoke`, run by `task smoke IMAGE=<tag>` and by the release workflow
  once per platform between the build and the merge. With the network
  disabled it: runs the template through the image's own `template`
  command, validates it and runs its full judged run under `--cpus 2`,
  timing both against a budget of 120 s
  ([[SC-00046-the-template-checks-in-two-minutes-on-two-cpus]]), then runs
  the judged run again on a fresh copy and requires byte-identical records
  ([[INV-00018-two-judged-runs-give-byte-identical-records]]); runs every
  verifier once pass-through and the judged run in a directory owned by a
  non-root user (a bound host directory on Linux, a named volume elsewhere)
  and requires every entry owned by that user and no change outside
  `.build/` but tlapm's documented `.tlacache/`
  ([[SC-00047-the-smoke-suite-leaves-a-clean-tree-and-no-root-owned-file]],
  [[INV-00012-files-a-run-creates-belong-to-the-directorys-owner]]); runs
  every mutation fixture of
  [[WS-00015-fixtures-captured-from-the-pinned-builds]] as a judged check
  through a manifest kept beside the fixture under `judged/` and requires
  exit 69 with the declared non-pass verdict and a kept outcome of
  `NOT_APPLICABLE`, or, where validation refuses the mutation (rule R7),
  exit 67 with exactly the findings kept in `judged/findings.txt`
  ([[INV-00001-a-check-passes-only-on-its-declared-outcome-and-property]]).
  Results go to `smoke.json` in a fixed key order beside the run record,
  for the release notes of [[WS-00027-publication-to-ghcr-as-0-1-0]].
- `smoke compare` is the two-platform comparison of
  [[SC-00045-the-template-records-of-both-platforms-differ-only-in-the-platform]]:
  both records in the judge's stable layout, equal byte for byte once the
  platform field is cleared. Because the record names each tool's artefact
  sha256 for its platform and tlapm's arm64 archive has another digest than
  amd64's, the comparison treats a per-platform artefact digest as it treats
  the platform field: it must be present on both sides and is not compared
  for equality, as `PlatformDifferences` already does for
  [[SC-00044-both-platform-images-report-the-same-tool-versions]]. SC-00045
  and INV-00018 are read with this exception; successor notes may state it.
- A mutation that validation refuses is acceptable evidence for INV-00001:
  validation is the designed first defence and cannot produce a pass, and
  the expected findings are pinned.
- The timed run uses a fresh copy of the template, never the owned
  directory, so warm caches cannot flatter the timing; the three judged runs
  of the suite stay separate for the same reason.

## Rationale

One program with flags and a results file fits a suite that CI attaches to
a release better than a tagged test; running it per platform before the
merge keeps a bad platform image out of the manifest. Excepting the
per-platform digests is the only reading under which a tlapm built per
platform from one commit ([[D-043-tlaps-for-linux-arm64-is-built-from-a-fork-of-tlapm-and-the-changes-go-upstream]])
can give records that "differ only in the platform". Rivals considered: a
build-tagged test package (no flags, no results file); recording no artefact
digests in the record (loses the citation Otto needs). What would overturn
it: the owner wanting the digests compared and the record changed to carry
them per platform elsewhere.

## Consequences

- The release workflow of
  [[D-066-the-base-image-is-pinned-in-the-pins-file-and-licence-texts-the-artefacts-lack-are-kept-in-the-repository]]
  gains a `smoke` job per platform (the arm64 one failing until
  [[WS-00023-tlaps-for-linux-arm64-from-the-fork]]) and the merge job runs
  `smoke compare` before merging.
- tlapm's pass-through `.tlacache/` beside the module is the one tolerated
  change outside `.build/`; moving it with `--cache-dir`, which D-063 found,
  is a later pass-through default and removes the exception.
- Nine manifests under `fixtures/mutation-*/judged/` make each mutation a
  judged check; they declare `counter.translation` where `Counter.tla` is
  listed, as rules R14 and R15 require.

## Sources

- The executing agent's runs of 2026-11-21 against `daidalos:ws-00026`
  under emulation: `task smoke` exit 0 in volume mode, validation 3.6 s and
  judged run 70.1 s (73.8 s of the 120 s budget, indicative only), two
  records identical (sha256 `5653dc40…`), 158 entries owned by `1234:1234`,
  nine mutations judged FAIL, INCONCLUSIVE or refused as expected; `smoke
  compare` identical against a platform-switched copy and failing against a
  changed count; `task test`, `golangci-lint` with and without the `image`
  tag, `go vet` and `actionlint` clean.
- `internal/judging/record.go`, `pinIdentity`: the artefact sha256 recorded
  per platform.
