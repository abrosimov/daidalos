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
the observed outcome of every check, the verdict, and how far the result
reaches. Contrast and witness checks work for Quint as for TLA+. Liveness of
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
- The Quint outcome reader and its fixtures, and fixtures of TLC on a
  generated module.
- `daidalos.evidence.v0`: the reach of every check result, for every tool,
  and its column in the summary.
- The template: `counter.qnt`, the generated `counterLock.tla` and its two
  TLC configurations, with ten checks.
- A judged run that selects a TLC check on a generated module also runs the
  translation check that names it.
- `checkpins` refusing a Quint Apalache component of the image's Apalache
  version, since the build does not link the two copies.
- `cmd/quintnotices` and the third-party notices it writes.

Out: the findings layer, the approval directories, the re-layout of
WS-00030 to WS-00038, TLAPS, Alloy, P and replay of Quint traces.

## Done when

- Every check of the template passes in the image, two judged runs give
  byte-identical records, and two compilations of `counter.qnt` give the same
  bytes.
- The unit tests, the image tests, `buf lint`, `buf breaking` and
  golangci-lint pass, apart from failures that predate the stream.
- The image is built and tested for `linux/arm64`.
- The third-party notices of Deno, of V8 and of the crates linked into the
  Deno runtime are carried. Until then the image is not published: the v8
  crate at the version Deno 2.9.8 locks ships without its licence files,
  and which of V8's third-party code is linked depends on its build, so the
  notices cannot be produced from the pinned inputs alone. The notices of
  the npm packages the Quint binaries bundle and of the crates linked into
  the evaluator are carried, written by `cmd/quintnotices`.
- `journal.proto` stays in place while
  [[D-081-the-journal-schema-is-removed-until-an-implementation-writes-one]]
  is proposed.

## Notes for the executor

- The Apalache component is 0.62.4, the release Quint 0.35.0 expects; the
  image's own Apalache pin is 0.63.0, so the build keeps two copies and no
  link. When the versions become equal, `checkpins` refuses the pins file
  until supply links the copies.
- The no-go "Quint and other languages" in [[formal-verifier]] is lifted for
  Quint by D-078; the concept's body has landed and is not edited.
- The reach is proposed in
  [[D-082-every-result-line-states-how-far-its-result-reaches]].
