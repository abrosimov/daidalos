---
note_id: "20261126100000028"
created: 2026-11-26
language: en
type: note
subtype: workstream
retention: active
aliases:
  - "WS-00028"
implements:
  - "[[REQ-00039-the-manifest-schema-names-its-revision-and-a-reader-judges-unknown-keys-by-it]]"
  - "[[REQ-00033-keep-implicit-tool-output-in-scratch-and-write-as-the-directory-owner]]"
verifies: []
depends_on: []
agent: "software-engineer-go"
status: planned
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-opus-5-5
---
# WS-00028 — Spike: the libraries and tools under the model directory layout

The first of the work streams that carry out the owner's decisions D-069 to
D-073 on the on-disk format of a daidalos model: JWCC manifests named
`daidalos.jsonc`, units under `tla/`, `approved/` and `unreviewed/`
counterexamples, a lean manifest with derived facts, revision rules, anchor
placement and `init`. They land before [[stage-04-the-release]] publishes
0.1.0.

## Outcome

A recorded answer to each premise the later streams build on, settled by
running the pinned libraries and tools rather than by reading their names:

| Probe | Question | Settles |
| --- | --- | --- |
| P1 | Does the hujson formatter keep every comment of a manifest — at the top of the file, directly above a check object, at the end of a line, before a closing brace — and is its output stable when applied twice? Does a comment directly above an element of the `checks` array sit in that element's leading extra, so that an anchor can be attributed to one check? | [[WS-00030-reading-daidalos-jsonc-under-the-revision-rules]], [[WS-00032-reference-checks-and-anchor-placement]] |
| P2 | Does standardising a JWCC file keep every byte offset, so that a position found in the standardised text is the line and column of the author's file? In what form do the protobuf JSON reader's errors carry a position? | [[WS-00030-reading-daidalos-jsonc-under-the-revision-rules]] |
| P3 | Does the protobuf JSON reader accept the lowerCamelCase key of every manifest field? Does it also accept the original snake_case field name, which the lean manifest refuses? With unknown fields discarded, does it also drop an unknown enum name in a known field without an error? | [[WS-00029-the-reset-of-the-model-schema-and-the-evidence-fields]], [[WS-00030-reading-daidalos-jsonc-under-the-revision-rules]] |
| P4 | Do SANY, the PlusCal translator, TLC, Apalache (typecheck, check, test) and tlapm run and report as today when the mount is the repository root, the unit is `tla/Counter/`, the snapshot lies under `tla/Counter/.daidalos/snapshot/` mirroring the mount, each tool runs in the snapshot's copy of the unit, and every home, temporary, state and output directory lies under `tla/Counter/.daidalos/`? Where does tlapm put its cache? | [[WS-00033-units-in-the-commands-and-the-scratch-directory]] |
| P5 | Does Apalache read `<Module>.cfg` by itself when the module it checks has one beside it? The naming rule puts `Counter.cfg` next to `Counter.tla`, so an Apalache check of `Counter.tla` would take the TLC configuration's constants and invariants without the manifest saying so. | [[WS-00031-unit-discovery-the-layout-rules-and-the-derived-facts]] |
| P6 | Does TLC report the holding outcome, with no deadlock, for the module `daidalos init` writes: a module with an empty `Init` and `Next` and the configuration beside it? Does TLC accept a module with no variables? | [[WS-00035-the-init-command-and-the-templates-default-directory]] |
| P7 | With the mount read-only, does a pass-through parse and a model check still run with the scratch directory outside the mount, as today, when the working directory is the repository root? | [[WS-00033-units-in-the-commands-and-the-scratch-directory]] |

## Scope

In:

- throwaway probes: Go programs or tests against the hujson module and the
  protobuf JSON reader at the versions `go.mod` will pin, and pass-through
  runs of the tools in the image `task image:build` builds today, on a copy
  of the template laid out by hand as `tla/Counter/`
- the result of every probe, recorded as described under "Done when"

Out:

- any change to production code, the schemas or the template; the streams
  named in the table apply the results

## Done when

- Each of P1 to P7 has a yes or no answer with the command or program that
  produced it and its output.
- A result that changes a later stream's rule (for example P3 showing that
  snake_case keys are accepted, P5 showing that Apalache reads
  `<Module>.cfg`, P6 showing that TLC refuses a module without variables) is
  written as a proposed decision note and linked from that stream's
  frontmatter; the others are cited in the later stream's pull request.
- The probes are not committed as tests; the later streams' tests cover the
  behaviour they rely on.

## Notes for the executor

- The image probes need Docker and the image of today's `master`; nothing in
  the image changes.
- The hujson dependency is new to `go.mod`; it has no tagged release, so
  the probe pins the pseudo-version the later stream will pin. Pins,
  Renovate and CI are outside this work.
- The protobuf JSON mapping states that parsers accept both the
  lowerCamelCase name and the proto field name; P3 checks the pinned
  `google.golang.org/protobuf` against that statement.
- Current behaviour to compare with: the scratch layout of
  `internal/execution` (`.build/` under the working directory, a temporary
  directory outside a read-only mount) and the snapshot of
  `internal/judging` ([[D-040-a-judged-run-starts-only-on-a-valid-model-and-runs-on-a-snapshot]]).

## Evidence

- Repository `daidalos`, branch `model_directory_layout` at the commit after
  `ca5e7f4`, read on 2026-11-26: `internal/execution/run.go`,
  `internal/judging/snapshot.go`, `internal/judging/command.go`,
  `internal/validation/manifest.go`.
- pkg.go.dev page of `github.com/tailscale/hujson`, fetched 2026-11-26:
  standardising replaces every comment and trailing comma with a space "in
  order to preserve the original line numbers and byte offsets"; comments
  live in the syntax tree's `BeforeExtra` and `AfterExtra` fields; the page
  does not state how the formatter treats comments, hence P1.
- pkg.go.dev page of `google.golang.org/protobuf/encoding/protojson`,
  fetched 2026-11-26: "If DiscardUnknown is set, unknown fields and enum name
  values are ignored", hence the enum half of P3.
