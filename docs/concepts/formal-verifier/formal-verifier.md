---
note_id: "20261031150000001"
created: 2026-10-31
language: en
type: note
subtype: concept
retention: active
aliases: []
status: wip
authorship: agent
assistant: claude-fable-5-1
source_refs:
  - "tla-toolkit-plan-prompt.md (owner's plan prompt, iCloud Drive, read 2026-10-31)"
  - "abrosimov/apme master 8f3a049, tla-models/ and docs/"
  - "abrosimov/nomos 51455e1, tla/ and proto/nomos/tla/v1/"
  - "abrosimov/devbox-setup e098863, roles/devbox/files/dot_ai/"
  - "abrosimov/kadmos 09e0352, standards/"
  - "https://github.com/tlaplus/Examples (fetched 2026-10-31)"
fpf_patterns: []
---
# formal-verifier — product specification

## Problem

**Signal.** Three repositories keep TLA+ models and run them three ways.
apme runs a Go runner over a text-protobuf catalogue and pins TLC 1.7.4;
nomos runs shell scripts and a Python validator over one manifest per model
directory and pins TLC 1.8.0; the devbox prototype installs the tools on a
macOS host and describes a third layout. None of the three can run the
others' models, two TLC versions are in use, and no machine without Java,
OCaml and Isabelle can run a TLAPS proof. The evidence is in
[[product-specification-research]].

**Entity of concern.** One TLA+ model directory, as checked: its modules,
its configurations, its manifest of checks with the outcome each must report,
and the pinned tools that produce those outcomes.

**Claim family.** Anticipated condition: each new repository with a model
invents a fourth runner and a fourth layout, and the discipline apme keeps
(every check declares its outcome; a check that must be violated and is not
is a deviation) holds only where its runner happens to enforce it.

**Why this is not a wish.** The divergence is observable file by file
([[product-specification-practice-comparison]]), and the owner has decided
the shape of the answer: one public tool, in Go, that works on a directory
and sets its standard (**Agreed**,
[[D-003-the-tool-works-on-a-directory-and-sets-its-standard]]).

**Acceptance probe.** A person or an agent with only Docker pulls one public
image, copies the template model directory, and runs every verifier the owner
listed against it, on `linux/amd64` and on `linux/arm64`, with each check
reporting the outcome its manifest declares.

**Honest next use.** The first product is deliberately narrow (**Agreed**,
[[D-013-the-first-product-is-the-image-the-template-and-the-rules]]): the
image, the template directory with its manifest, and the rules for creating
a model. The Go CLI that fetches tools itself, its packages, `doctor`, the CI
tiers, the performance work of apme's PC-00011 and the migration of apme and
nomos follow on top of it.

## Personas and goals

### Mira the model author

**Context.** Mira writes and maintains the TLA+ models of a Go repository —
apme's layered workflow model or one of nomos's protocol slices. In practice
she is the owner wearing the modeller's hat.

**Goal.** Every model she keeps, in any repository, is checked the same way,
and every check reports exactly the outcome she declared for it.

**Current pain.** Each repository carries its own runner, pin file and CI
job; moving a habit from apme to nomos means rewriting the tooling, and a
trap one repository learnt (nomos's `skeleton/CHECKLIST.md`) is invisible to
the other.

### Otto the modelling agent

**Context.** Otto is the `formal-model-writer` agent of the devbox prototype,
running in a sandboxed session that has Docker but no JDK, no OCaml and no
Isabelle.

**Goal.** Otto can cite every verdict it reports: which tool, which pinned
version, which check, which outcome — and an owner can rerun it and get the
same record.

**Current pain.** The prototype installs the tools into the host's home
directory, on macOS only, from release assets that upstream re-publishes in
place, so a verdict cannot be tied to an exact build.

### Petra the outside adopter

**Context.** Petra is an engineer outside the owner's projects who found the
public repository while looking for a way to run TLA+ tools in CI.

**Goal.** Petra runs TLC, Apalache or TLAPS on her own specification with one
pull, and lays out her model so that a colleague can rerun it unchanged.

**Current pain.** No official TLA+ image exists (research facet); TLAPS with
its back ends is the hardest of the tools to install; the community manifest
of `tlaplus/Examples` records a failure class but not which property must
fail.

## Appetite

**Proposal.** One six-week cycle for all three elements together. This is a
constraint, not an estimate. The order in which scope is cut if the cycle runs
short is fixed in advance:

1. The manifest-driven commands judge only TLC and Apalache checks; TLAPS
   proofs stay pass-through
   ([[REQ-00019-run-declared-checks-and-judge-their-outcomes]] narrows).
2. Coverage and `dot` checks stay pass-through.
3. If TLAPS for `linux/arm64` is not built by the end of week three, the
   fallback the owner picks in
   [[OQ-003-what-the-arm64-image-ships-if-tlaps-cannot-be-built-for-it]]
   applies.

The image's pass-through of every listed verifier, the manifest schema, the
template and the rules are never cut.

## Solution

Three elements, connected through one file: the model directory's
manifest.

1. **The image** ([[product-specification-image]]). One public `full` image
   for `linux/amd64` and `linux/arm64` holding every tool the owner listed at
   pinned, sha256-verified versions (**Agreed**,
   [[D-009-one-full-public-docker-image-for-amd64-and-arm64]]). Its entrypoint
   is a small Go binary (**Proposal**,
   [[D-014-the-image-entrypoint-is-a-small-go-binary]]) that does two
   things:
   - runs any verifier by name, with its own arguments, against the mounted
     directory, with every registry library already on the search path;
   - reads the manifest: validates the directory against the rules, lists its
     checks, runs checks by id and judges each against its declared outcome,
     and writes the record of the run.
2. **The template model directory**
   ([[product-specification-model-directory]]). The layout and the manifest:
   modules, configurations, checks with tool, mode and expected outcome, kept
   evidence, links to notes by code anchor, held or active status. Each field
   names where it came from: apme's catalogue, nomos's manifest,
   `tlaplus/Examples`' `manifest.json`, or — where none has it — a new field
   (**Proposal**, [[D-015-one-text-protobuf-manifest-per-model-directory]]).
3. **The rules for creating a model**
   ([[product-specification-model-rules]],
   [[product-specification-libraries]]). What a directory must contain, how a
   check declares its outcome, how PlusCal is used, how libraries are
   referenced, how counterexamples are kept (options laid out, not decided),
   how a model links to notes, how held and active are declared. The rules
   that a machine can check are the entrypoint's validation; the rest are
   authoring guidance.

A typical session, as Mira or Otto would run it (illustrative; the command
names are the engineers' to settle):

```text
docker run --rm --network none --user "$(id -u):$(id -g)" \
  -v "$PWD":/work -w /work/tla/bounded_call \
  ghcr.io/abrosimov/<name>:<version> validate
... check '*'          judged run of every declared check
... tlc -config BoundedCall_cancel.cfg BoundedCall.tla    pass-through
```

## Key decisions and alternatives

Each decision note carries its rivals and reasons; this list only says what
each settles.

- Entrypoint inside the "Go only" decision:
  [[D-014-the-image-entrypoint-is-a-small-go-binary]] (rivals: shell
  `ENTRYPOINT` per tool, one image per tool, `docker run --entrypoint`).
- Manifest name, format and origin:
  [[D-015-one-text-protobuf-manifest-per-model-directory]].
- Layout: [[D-016-the-manifest-lists-paths-and-two-directories-are-reserved]].
- Configurations on disk, no constant inheritance in the first version:
  [[D-017-a-check-names-a-configuration-file-on-disk]].
- Outcome vocabulary: [[D-018-the-expected-outcome-vocabulary]].
- Held and active: [[D-019-held-and-active-are-declared-per-model]].
- Note links: [[D-020-models-link-to-notes-by-code-anchor]].
- Counterexamples: [[D-021-each-model-declares-its-counterexample-policy]].
- Libraries: [[D-022-libraries-are-referenced-by-registry-name]].
- Pinning and mirroring: [[D-023-tools-are-pinned-in-one-file-and-mirrored]],
  [[D-024-the-first-tool-pins]].
- TLAPS on arm64: [[D-025-tlaps-for-arm64-is-built-from-source]].
- Publication: [[D-026-the-image-is-published-to-ghcr-with-immutable-version-tags]].

## Rabbit holes

- **Upstream assets that change under a fixed name.** The `v1.8.0` jar of
  `tlaplus/tlaplus` and the `1.6.0-pre` archives of `tlaplus/tlapm` are
  pre-releases re-uploaded in place; a sha256 pin on them stops a later
  rebuild. The answer is to mirror each verified artefact
  ([[D-023-tools-are-pinned-in-one-file-and-mirrored]]).
- **TLAPS on `linux/arm64`.** Upstream publishes no Linux arm64 build, and
  its back-end recipe downloads an x86-64 Z3; the tlapm release workflow
  retries its own build up to five times. Treat the arm64 build as the
  riskiest item of the cycle and time-box it
  ([[D-025-tlaps-for-arm64-is-built-from-source]],
  [[OQ-003-what-the-arm64-image-ships-if-tlaps-cannot-be-built-for-it]]).
- **Apalache's native solver on arm64.** Apalache 0.62.4 loads Z3 through
  `z3-turnkey` 4.14.1; that it runs on `linux/arm64` is not verified. The
  arm64 smoke suite must include an Apalache `check`.
- **Byte-stable PlusCal.** nomos strips trailing whitespace from the
  translator's output with `perl`; the entrypoint must produce the same bytes
  or every staleness check flips at once.
- **Ownership and scratch space in a bind mount.** A container that writes as
  root leaves files Mira cannot delete; SANY unpacks standard modules into
  `java.io.tmpdir`, which apme gives each run its own. Write as the caller,
  and only under the scratch directory.
- **Configuration leaking in.** Apalache reads `.apalache.json` from the
  working directory and `~/.tlaplus/apalache.json` unless told otherwise; a
  judged run must not depend on either.
- **Reading outcomes.** nomos greps for the exact TLC message, Examples maps
  TLC's exit code, apme parses TLC's `-tool` output. A judged outcome needs
  both the class (from the exit code) and the violated property's name.
- **Dependencies outside the mount.** nomos's `process_hosting` extends four
  sibling models; mounting only the model directory hides them.

## No-gos

Excluded from this product; each is a later horizon, not a deferred part of
this one.

- The Go CLI that fetches the pinned tools itself, its GoReleaser packages,
  and `doctor` (**Agreed** as a later product,
  [[D-010-goreleaser-packages-fetch-pinned-tools-and-doctor-checks-the-host]]).
  Shaping constraint kept now: the manifest and the pins are protobuf, so the
  CLI reads them through the same generated types.
- The two CI tiers (**Agreed** later,
  [[D-007-ci-runs-a-cheap-tier-per-pull-request-and-a-full-tier-weekly]]).
  Shaping constraint kept now: a check's tool and mode are enough for CI to
  select the cheap tier, so the manifest carries no tier field.
- Performance work on apme's PC-00011: one Apalache run per induction step,
  server mode or JVM reuse, profiling commands, parallelism for two cores.
  Shaping constraint kept now: an Apalache check lists several invariants, so
  a later runner can prove them in one run.
- Migration of apme and nomos. Shaping constraint kept now: every apme
  catalogue check and every nomos variant must be expressible in the
  manifest; the comparison facet shows the mapping and its one gap.
- Constant inheritance between checks (apme's `base`), canonical trace forms
  (rivals (b) and (c) of apme's OQ-00032), trace validation of
  implementations, Quint and other languages, a slim image, native macOS or
  Windows builds, an editor or language server.

## What this concept is

A public toolkit for TLA+ work in any directory: first an image with every
verifier and a manifest-reading entrypoint, then (later) a CLI and packages.
It sets the standard for how a model directory is laid out and what its
manifest says, adopting existing practice and extending it.

## Decision status

Statements are labelled as `PROJECT_AGENTS.md` defines. **Agreed** statements
name an accepted decision; the owner's settled decisions are
[[D-001-the-toolchain-is-go-with-kong-and-task]] to
[[D-013-the-first-product-is-the-image-the-template-and-the-rules]].
**Proposal** statements name a `proposed` decision of this session, D-014 to
D-026. **Open** statements name an open question: the repository's name
([[OQ-001-the-repository-name]]), its licence ([[OQ-002-the-licence]]) and
the arm64 fallback (OQ-003). The repository is called `formal-verifier` in
this package until OQ-001 is answered; `<name>` marks every place the answer
changes.

## Facets

- [[product-specification-research]] — what was read and fetched, and what
  each source settles.
- [[product-specification-practice-comparison]] — apme, nomos, the devbox
  prototype and `tlaplus/Examples`, feature by feature.
- [[product-specification-image]] — what is in the image and what its
  entrypoint does.
- [[product-specification-model-directory]] — the template layout and the
  manifest, field by field with provenance.
- [[product-specification-model-rules]] — the rules for creating a model, and
  the counterexample options.
- [[product-specification-libraries]] — the library registry and how a model
  references it.

## Evidence

- Owner's plan prompt `tla-toolkit-plan-prompt.md` (iCloud Drive, read
  2026-10-31), sections "What exists", "What I have decided" and "What the
  plan must settle".
- The caller's brief of 2026-10-31 relaying the owner's narrowing to the
  image, the template and the rules.
- The sources and their editions are listed in
  [[product-specification-research]].
