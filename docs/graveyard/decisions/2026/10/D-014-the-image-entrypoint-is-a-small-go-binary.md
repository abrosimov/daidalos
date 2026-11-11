---
note_id: "20261031150000114"
created: 2026-10-31
language: en
type: meta
subtype: decision
retention: buried
aliases:
  - "D-014"
status: superseded
supersedes: []
superseded_by:
  - "[[D-027-the-entrypoint-stays-the-parent-of-the-tool-it-starts]]"
authorship: agent
assistant: claude-fable-5-1
---
# D-014: The image's entrypoint is a small Go binary that selects a verifier and reads the manifest

## Decision

- The image's `ENTRYPOINT` is one statically linked Go binary built from this
  repository, with its command line in Kong
  ([[D-001-the-toolchain-is-go-with-kong-and-task]]).
- Its first argument selects a verifier (SANY, TLC, the PlusCal translator,
  Apalache, TLAPS) and every further argument goes to that verifier
  unchanged; the binary supplies the JVM, classpath, library search path,
  scratch directory and, for Apalache, an explicit empty configuration, then
  replaces itself with the tool's process so that the tool's output and exit
  status reach the caller unchanged.
- It also carries the manifest-driven commands — validate, list, check by id,
  report the tools — described in [[product-specification-image]].
- It is the seed of the later CLI: the same module, the same generated types,
  the same commands.

## Rationale

The image needs something that maps "which verifier" to a JVM command line
with the right classpath and paths, and the owner has ruled out tooling in
another language. Rivals considered:

- one shell `ENTRYPOINT` script with a `case` per tool: the obvious Docker
  idiom, but it is tooling in another language, and it cannot read the
  protobuf manifest;
- no entrypoint, the user passing `--entrypoint java …` or `apalache-mc`:
  no language added, but every user repeats the classpath and library path,
  and the image could not read the manifest at all;
- one image per tool (as Apalache publishes its own): contradicts the one
  `full` image ([[D-009-one-full-public-docker-image-for-amd64-and-arm64]]).

A Go binary is the only rival that stays inside the language decision and
can read the manifest through generated types. It costs a small build stage
and a binary to version with the image. What would overturn it: a tool whose
start-up cannot be expressed as one process the binary hands over to.

## Consequences

- [[REQ-00001-run-a-named-verifier-on-a-mounted-directory]] to
  [[REQ-00023-ship-a-template-model-directory]] are the binary's behaviour.
- The image needs no shell at run time; a build stage may use one only to
  invoke upstream build systems
  ([[D-025-tlaps-for-arm64-is-built-from-source]]).

## Sources

- Owner's plan prompt `tla-toolkit-plan-prompt.md` (iCloud Drive, read
  2026-10-31), "What I have decided".
- apme `master` `8f3a049`, `cmd/tlam/main.go`: a Kong runner with a model
  directory flag, the precedent for the command set.
- Apalache `docs/src/apalache/installation/docker.md` (fetched 2026-10-31):
  the per-tool image `ghcr.io/apalache-mc/apalache`.
