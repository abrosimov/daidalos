---
note_id: "20261207120000142"
created: 2026-12-07
language: en
type: note
subtype: workstream
retention: active
aliases:
  - "WS-00042"
implements:
  - "[[D-078-quint-is-carried-for-safety-and-liveness-is-checked-only-by-tlc-on-the-generated-module]]"
verifies: []
depends_on:
  - "[[WS-00039-spike-quint-beside-the-pinned-tla-tools]]"
agent: "software-engineer-go"
status: in-progress
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-opus-5-5
---
# WS-00042 — Quint carried and judged

## Outcome

A model directory that holds a Quint model declares its checks in the
manifest and gets back, from one offline run of the image, the declared and
the observed outcome of every check and the verdict. Contrast and witness
checks work for Quint as for TLA+. Liveness of
a Quint model is checked by TLC on the committed module that
`quint compile --target tlaplus` generates, as
[[D-078-quint-is-carried-for-safety-and-liveness-is-checked-only-by-tlc-on-the-generated-module]]
states.

## Scope

In:

- `pins.env`: the pin `quint` (standalone binary for `linux/amd64` and
  `linux/arm64`) with the components `deno`, `evaluator` and `apalache`, and
  their licence texts.
- The entrypoint's verifier `quint`: `QUINT_HOME` set to the image's copy,
  an Apalache server started on a free loopback port for `compile` and
  `verify`, and the refusals of `verify --temporal` and `--backend tlc`.
- `daidalos.model.v0`: `TOOL_QUINT`, its five modes and `QuintOptions`;
  validation refusing a temporal property on Apalache, from Quint and from
  TLA+.
- The Quint outcome reader and its fixtures.
- The run record carries each check's command, options and counts; how far
  a result reaches is written by the formal-model agent, not by daidalos.
- The template: `counter.qnt`, the generated `counterLock.tla` and its two
  TLC configurations, with eight checks.
- A judged run that selects a TLC check on a generated module also runs the
  translation check that names it.
- D-078's "one copy and a link", implemented as `checkpins` refusing a
  Quint Apalache component of the image's Apalache version, since the build
  does not link the two copies.
- `cmd/quintnotices`, run by the release to write the third-party notices
  of the npm packages the Quint binaries bundle and of the crates linked
  into the evaluator into the image's licence directory and the GitHub
  release; they are not kept in git.

Out: the findings layer, the approval directories, the re-layout of
WS-00030 to WS-00038, TLAPS, Alloy, P and replay of Quint traces.

## Done when

- Every check of the template passes in the image, two judged runs give
  byte-identical records, and two compilations of `counter.qnt` give the same
  bytes.
- The unit tests, the image tests, `buf lint`, `buf breaking` and
  golangci-lint pass, apart from failures that predate the stream.
- The image is built and tested for `linux/arm64`.
- The image carries, beside Deno's licence, a `NOTICE` that names where the
  licences of Deno, V8 and V8's third-party components are, since the v8
  crate ships none of their files; this does not block publication. A
  released image carries the notices `cmd/quintnotices` writes.
- `journal.proto` stays in place while
  [[D-081-the-journal-schema-is-removed-until-an-implementation-writes-one]]
  is proposed.

## Notes for the executor

- Kept counterexamples, Quint's included, are laid out as the proposed
  [[D-084-a-kept-counterexample-holds-its-full-trace-with-each-state-on-one-line]]
  states.
- `quint compile` output is byte-stable at `--verbosity=1` with the
  external Apalache server, which also keeps its port and output directory
  private to the run.
- The Apalache component is 0.62.4, the release Quint 0.35.0 expects; the
  image's own Apalache pin is 0.63.0, so the build keeps two copies and no
  link. When the versions become equal, `checkpins` refuses the pins file
  until supply links the copies.
- The no-go "Quint and other languages" in [[formal-verifier]] is lifted for
  Quint by D-078; the concept's body has landed and is not edited.
