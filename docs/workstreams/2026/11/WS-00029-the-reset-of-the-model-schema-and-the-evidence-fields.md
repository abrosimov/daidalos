---
note_id: "20261126100000029"
created: 2026-11-26
language: en
type: note
subtype: workstream
retention: active
aliases:
  - "WS-00029"
implements:
  - "[[REQ-00039-the-manifest-schema-names-its-revision-and-a-reader-judges-unknown-keys-by-it]]"
  - "[[REQ-00038-keep-every-expected-violations-counterexample-and-compare-it-structurally]]"
  - "[[REQ-00020-write-the-record-of-a-run]]"
verifies: []
depends_on: []
agent: "software-engineer-go"
status: planned
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-opus-5-5
---
# WS-00029 — The reset of the model schema and the evidence fields

## Outcome

`daidalos.model.v0` is reset once, before 0.1.0, to the lean manifest of
D-069 to D-073, and the evidence and vector packages gain the fields the new
counterexample and scenario files need. The breaking-change check restarts
from the reset.

The lean manifest, by field:

| Part | Declared | Derived (not in the file) | Removed |
| --- | --- | --- | --- |
| Manifest | `schema` (exactly `daidalos.model.v0`), `revision` (a positive whole number), `status`, `notes`, `constructs`, `dependsOn`, `checks` | model name (the unit directory's name), module list, PlusCal flag, libraries | `model`, `qualification`, `assumptions`, `libraries`, `module` / `ModuleDeclaration`, `source_dependencies` (now `dependsOn`, same meaning) |
| Check | `id`, `tool`, `mode`, `module`, `config`, `expect`, `claim`, `constructs`, `notes`, `deadlockReason`, `simulate`, `apalache`, `dumpDot`, `project`, `workers`, `timeout`, `heap` | — | — |

Every key is the field's lowerCamelCase JSON name. The option tables of the
schema's header, the outcome vocabulary and the projection rules are
unchanged.

The other packages:

| Message | Gains | Meaning |
| --- | --- | --- |
| `daidalos.evidence.v0.Counterexample` | `revision` | the revision of the counterexample format the writer used, so that a later reader can tell an older file |
| `daidalos.evidence.v0.Counterexample` | `native {format, sha256}` | the tool's own trace file the counterexample was converted from: its format (TLC's JSON trace dump or Apalache's ITF) and the sha256 of its bytes |
| `daidalos.vector.v0.Vector` | the digest of the approved counterexample it was projected from | lets a run tell a scenario that no longer belongs to its counterexample |
| `daidalos.evidence.v0.RunRecord` | the manifest's revision, the reader's revision, every warning with its file, line and column, and every ignored key by its path | the reading of the manifest, part of the record of the run |

## Scope

In:

- `proto/daidalos/model/v0/manifest.proto`, `proto/daidalos/model/v0/listing.proto`
  (the listing names the model as derived), `proto/daidalos/model/v0/README.md`
- `proto/daidalos/evidence/v0/counterexample.proto`,
  `proto/daidalos/evidence/v0/run_record.proto` and their READMEs
- `proto/daidalos/vector/v0/vector.proto` and its README
- the schema samples under `proto/daidalos/model/v0/testdata/`: the
  conformance sample becomes a `.jsonc` file exercising every declared field,
  tool, admissible mode, outcome class and kind; the refused samples
  (misspelt key, a counterexample policy field) become `.jsonc` files; the
  samples of the other packages gain the new fields
- the `proto:breaking` task of `Taskfile.yml`: it passes on the change that
  lands the reset and compares against `master` again from the next change
- the generated code under `internal/pb` regenerates; Go code that stops
  compiling because a field was removed is fixed only as far as compiling
  needs, with the rules that read the removed fields deleted (their
  replacements are later streams)

Out:

- the reader of `daidalos.jsonc` ([[WS-00030-reading-daidalos-jsonc-under-the-revision-rules]])
- the conversion of `registry.txtpb` and of the converter vector files (a
  follow-up outside this work)
- the CI workflow's own breaking-change step (see "Notes for the executor")

## Done when

1. Given the conformance sample, when it is standardised and read by the
   protobuf JSON reader into the generated manifest type with unknown fields
   refused, then it reads with no error, and every declared field is set.
2. Given a manifest sample that carries `model`, `qualification`,
   `assumptions`, `libraries` or `module`, when it is read as in 1, then the
   reader refuses it as carrying an unknown field.
3. Given the reset branch, when `task proto:breaking` runs, then it exits 0;
   given a later branch that removes or renumbers a field of the reset
   package, then it exits non-zero.
4. `go tool buf lint` and `go tool buf format --diff --exit-code` pass.
5. `task test` builds every package; tests that read removed fields are
   deleted or rewritten by the test writer, not skipped.
6. The new evidence and vector fields appear in the stable JSON layout of a
   sample counterexample, run record and vector, and a sample written before
   this change (without them) still reads.

## Notes for the executor

- Binding: D-069 to D-073 (the owner's decisions on the on-disk format, being
  written alongside this plan), [[D-045-every-schema-package-carries-the-suffix-v0-and-the-image-starts-at-0-1-0]],
  [[D-056-the-manifest-schema-reserves-no-names-prefixes-enum-values-and-places-resource-limits-on-the-check]]
  (no `reserved`: a removed field is simply absent).
- The one-time reset is the owner's decision; the field numbers may be
  reassigned freely within it. Nothing has been published yet.
- The check's `notes` and `dumpDot` stay declared: the brief lists the
  check's "options" without naming them, `dumpDot` is the one TLC option not
  named otherwise, and the rule that a check of kind FINDING names its
  problem card in `notes` ([[D-071-evidence-is-kept-by-approval-state-in-approved-and-unreviewed]])
  reads the check's `notes`.
- The CI workflow runs its own `buf breaking` against the base of the pull
  request, so the reset changes that step together with the task: both skip
  the comparison when the base holds the schema from before the reset, and
  compare again once the reset has landed.
- Unit tests are written by the unit-test-writer after this stream's code.
- Result P3 of [[WS-00028-spike-the-libraries-and-tools-under-the-model-directory-layout]]
  decides whether the JSON names need anything beyond the default.

## Evidence

- `proto/daidalos/model/v0/manifest.proto`, `proto/daidalos/evidence/v0/counterexample.proto`,
  `proto/daidalos/vector/v0/vector.proto`, `Taskfile.yml` (task
  `proto:breaking`) and `.github/workflows/ci.yml` (step "No breaking change
  to the manifest schema"), branch `model_directory_layout`, read on
  2026-11-26.
