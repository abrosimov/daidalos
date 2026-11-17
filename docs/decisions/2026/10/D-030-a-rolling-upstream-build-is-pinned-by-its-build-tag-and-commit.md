---
note_id: "20261031180300030"
created: 2026-10-31
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-030"
status: accepted
supersedes:
  - "[[D-024-the-first-tool-pins]]"
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-030: A rolling upstream build is pinned by its build tag and commit, and the mirror is its source of record

## Decision

- A pin of an artefact published under a moving tag names the build it
  holds, not the tag: the upstream build identifier and source commit, the
  sha256, and the banner the tool prints. The moving tag is recorded only as
  where the artefact was first fetched.
- The first pins are those of D-024, with tla2tools named as build
  `2026.10.30.154139` of `tlaplus/tlaplus` commit `090e85c` (published under
  the moving tags `v1.8.0` and `rolling`), sha256
  `011267fca25d0752cf18894dd585cd28b96960c112ea8a20b823ea770e7e10cd`; and
  tlapm `1.6.0-pre` of 2026-10-30, amd64 sha256
  `e3e0732108a409f3a1643d3e47508da9181fa4df8f47fe8dec346035308f0744`, with its
  source commit read from the banner of that binary at the first build.
  Apalache `0.62.4`, Community Modules `202610262215` and the JDK are pinned
  as D-024 states.
- For such artefacts the mirror of
  [[D-023-tools-are-pinned-in-one-file-and-mirrored]] is the source every
  build reads; upstream is read once, to create the mirror.
- The image build refuses a tlapm pin whose binary does not accept
  `--strict`.

## Rationale

`v1.8.0` is not a release: the workflow of `tlaplus/tlaplus` force-moves
the `v1.8.0` and `rolling` tags on every push to master and deletes and
re-uploads the assets, and also creates an immutable CalVer tag per build;
the jar of 2026-10-30 is build `2026.10.30.154139`, whose tag points at
commit `090e85c`. A sha256 pin on `v1.8.0` therefore guarantees integrity
but not availability: the pinned bytes leave upstream at the next push to
master, and "1.8.0" will name a different jar tomorrow. The same holds for
tlapm's `1.6.0-pre`, whose release records no commit and whose assets are
recreated per build. Naming the build and commit lets a reader find the
source the bytes were built from and lets
[[D-031-tlaps-for-arm64-uses-the-upstream-back-end-versions-built-from-source]]
build arm64 from the same revision. Rivals considered: keep `v1.8.0` as the
version (misleading, and re-resolved by every reader); pin the older fixed
`v1.7.4` as apme does (loses the naming of temporal properties that
[[D-028-the-expected-outcome-vocabulary-read-from-exit-code-and-report]]
relies on); build tla2tools from the CalVer tag (a Java build inside the
image build for no gain over the mirror). What would overturn it: upstream
publishing assets under immutable tags.

## Consequences

- The pins file carries a build identifier and a source commit per pin;
  [[REQ-00013-report-the-tools-inside]] reports them.
- A rebuild of a released image needs only this repository's releases.
- nomos pins the same bytes from the moving URL; that is nomos's concern and
  is recorded here only as a fact.
- D-024 is superseded; its frontmatter names this decision.

## Sources

- GitHub API, 2026-10-31: `repos/tlaplus/tlaplus/releases` (`v1.8.0`
  pre-release, tag and asset created 2026-10-30T15:26:36Z and 15:45:52Z;
  `rolling` with the same digest), `git/refs/tags/v1.8.0` (commit
  `090e85c`), `git/refs/tags/2026.10.30.154139` and its tag object (commit
  `090e85c`, tagged 2026-10-30T15:50:02Z).
- `tlaplus/tlaplus` `.github/workflows/main.yml`, fetched 2026-10-31:
  `git tag -f v1.8.0`, `git tag -f rolling`, a CalVer tag per build, assets
  deleted and re-uploaded.
- GitHub API, 2026-10-31: `repos/tlaplus/tlapm/releases` (`1.6.0-pre`,
  target `main`, assets of 2026-10-30).
- <https://github.com/tlaplus/tlapm/issues/287>: closed 2026-10-17;
  `--strict` added.
