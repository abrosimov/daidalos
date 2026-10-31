---
note_id: "20261031150000004"
created: 2026-10-31
language: en
type: note
subtype: concept-detail
retention: active
concept: "[[formal-verifier]]"
status: wip
authorship: agent
assistant: claude-fable-5-1
source_refs:
  - "tlaplus/tlaplus, apalache-mc/apalache, tlaplus/tlapm, tlaplus/CommunityModules releases, fetched 2026-10-31"
  - "abrosimov/apme master 8f3a049, internal/tlamodels/ and cmd/tlam/"
fpf_patterns: []
---
# Product specification — the image

This note settles what the public image of [[formal-verifier]] contains, what
a person or an agent can do with it, and what it promises about its outputs.
It is read by whoever builds the image and by the authors of
[[REQ-00001-run-a-named-verifier-on-a-mounted-directory]] to
[[REQ-00016-set-jvm-options-per-run]] and the quality requirements
[[REQ-00024-two-platforms-with-identical-tools]] to
[[REQ-00028-anyone-can-pull-it]].

## What is inside

**Agreed** ([[D-004-the-tools-inside]],
[[D-009-one-full-public-docker-image-for-amd64-and-arm64]]): one `full`
image, public, for `linux/amd64` and `linux/arm64`, size not a concern.

| Tool | What the image offers | First pin (**Proposal**, [[D-024-the-first-tool-pins]]) |
|---|---|---|
| SANY | parse any module | inside `tla2tools.jar` |
| TLC | exhaustive check, `-simulate`, `-coverage`, `-dump dot` | `tla2tools.jar` of `v1.8.0`, sha256 `011267fc…7e10cd` |
| PlusCal translator | translate, and say whether the committed translation is current | inside `tla2tools.jar` |
| Apalache | `typecheck`, `check`, `simulate`, `test` | `0.62.4`, `apalache-0.62.4.tgz`, sha256 `b781b53b…aa2ef4` |
| TLAPS | `tlapm` with Zenon, Isabelle, Z3 and LS4 | `1.6.0-pre` of 2026-10-30; `linux/arm64` built from source ([[D-025-tlaps-for-arm64-is-built-from-source]]) |
| Community Modules | on every tool's search path, Java overrides on TLC's classpath | `202610262215`, `CommunityModules-deps.jar` |
| Apalache modules | on every tool's search path | from the Apalache archive |
| TLAPS library | on every tool's search path | from the tlapm archive |
| JDK | one runtime for every Java tool | one pinned Temurin release meeting the highest minimum (Apalache 0.62.4 recommends Java 25 and accepts 21) |
| entrypoint | selects a verifier; reads the manifest | built from this repository |

Nothing else is in the image's contract. A user may find a shell in it; no
behaviour depends on one.

## Who runs it, and how

The model directory, or a directory above it, is bind-mounted; the working
directory is the model directory. Every interaction is one `docker run`.
**Proposal** ([[D-014-the-image-entrypoint-is-a-small-go-binary]]): the
entrypoint is a small Go binary with two groups of commands.

### Pass-through: one verifier, its own arguments

The first argument names a verifier — SANY, TLC, the PlusCal translator,
Apalache, TLAPS — and every further argument is handed to that verifier
unchanged. The entrypoint adds only what makes the tool work in the image:
the JVM, the classpath with Community Modules, the library search path, a
scratch directory, and for Apalache an explicit, empty configuration so that
no `.apalache.json` is picked up by accident. Its exit status and output are
the tool's own ([[REQ-00014-pass-tool-outcomes-through-unchanged]]).

| Given | When | Then |
|---|---|---|
| Petra's `Spec.tla` and `Spec.cfg` in the mounted directory | she runs the image with the TLC verifier and `-config Spec.cfg Spec.tla` | TLC's own output appears and the container exits with TLC's exit status |
| a module that `EXTENDS SequencesExt` | Otto runs SANY on it with no extra flags | it parses, because Community Modules are on the search path |
| a verifier name that does not exist, `tlcc` | Petra runs it | the container exits with the entrypoint's usage code and lists the verifiers by name |

### Manifest-driven: the model directory as declared

These commands read `manifest.txtpb`
([[product-specification-model-directory]]) and apply the rules of
[[product-specification-model-rules]].

- **Validate** the directory: the manifest against its schema, every
  machine-checkable rule, every module parsing
  ([[REQ-00017-validate-a-model-directory]]).
- **List** the declared checks with tool, mode, expected outcome and kind
  ([[REQ-00018-list-the-declared-checks]]).
- **Check** one or more checks by id or wildcard: run each with the declared
  tool and mode, judge it against its declared outcome, and report `pass`,
  `fail` or `inconclusive` per check
  ([[REQ-00019-run-declared-checks-and-judge-their-outcomes]]); write the
  record of the run ([[REQ-00020-write-the-record-of-a-run]]); keep or
  compare counterexamples as the model declares
  ([[REQ-00021-keep-or-derive-counterexamples-by-declared-policy]]).
- **Report the tools**: every pinned tool's version, the sha256 it was
  verified against, and its banner
  ([[REQ-00013-report-the-tools-inside]]).

These commands are the seed of the later Go CLI: the CLI reads the same
manifest through the same generated types and adds fetching the tools on a
host; nothing of the image's command set is to be thrown away.

## What it writes, and where

- Only inside the mount, and only under the model's scratch directory
  `.build/`, except a kept counterexample, which is written to
  `counterexamples/` and only on an explicit request
  ([[REQ-00015-write-only-inside-the-model-directory-as-the-caller]],
  [[D-016-the-manifest-lists-paths-and-two-directories-are-reserved]]).
- As the user the caller names; never root-owned files in the caller's tree.
- No network at run time
  ([[REQ-00027-runs-without-network]]): everything a run needs is in the
  image.

## Exit status of the entrypoint

Pass-through commands exit with the tool's status. The manifest-driven
commands use a small fixed set, following apme's `tlam`
(`cmd/tlam/main.go`): success; a check failed, deviated or was inconclusive;
the manifest or the arguments are invalid; a pinned tool is missing or does
not match its pin. The exact numbers are the engineers'; they are documented
and never reuse a tool's own codes for another meaning.

## JVM options

A run may set the JVM's heap and options, as Apalache's `JVM_ARGS` and apme's
per-check `heap` do ([[REQ-00016-set-jvm-options-per-run]]). A judged check
takes its heap from the manifest first.

## Building and publishing

**Proposal** ([[D-023-tools-are-pinned-in-one-file-and-mirrored]],
[[D-026-the-image-is-published-to-ghcr-with-immutable-version-tags]]):

- The pins live in one text-protobuf file in this repository: per tool, its
  version, upstream URL, mirror URL, sha256 per platform where the artefact
  differs, and banner. The build refuses an artefact whose sha256 differs,
  on every platform ([[REQ-00025-every-artefact-is-verified-by-sha256]]).
- Every verified upstream artefact is attached to this repository's own
  release, because two of the upstream sources re-publish under a fixed name;
  a rebuild reads the mirror when upstream has moved.
- Each platform is built natively (GitHub's free `ubuntu-24.04-arm` runner
  for arm64) and the two are merged into one multi-platform tag
  ([[REQ-00024-two-platforms-with-identical-tools]]).
- Published to `ghcr.io/abrosimov/<name>` under an immutable version tag;
  the image's labels carry every tool version and the digest is published
  with the release ([[REQ-00026-results-are-reproducible]],
  [[REQ-00028-anyone-can-pull-it]]).
- Each platform's image runs a smoke suite before it is published: the
  template directory's checks and one call of every verifier.

## Later horizons that shape the image now

- The future CLI fetches the same pins on a host and verifies them the same
  way, so the pins file is protobuf and lives outside the image's build
  recipe (**Agreed**,
  [[D-010-goreleaser-packages-fetch-pinned-tools-and-doctor-checks-the-host]]).
- Apalache server mode and JVM reuse belong to the performance horizon; the
  image only has to contain an Apalache that offers them.

## Evidence

- Releases and digests from the GitHub API, 2026-10-31: see
  [[product-specification-research]].
- apme `8f3a049`, `internal/tlamodels/tlc/tlc.go:194-212` (per-run
  `java.io.tmpdir`, `-XX:+UseParallelGC`) and `cmd/tlam/main.go` (exit
  codes).
