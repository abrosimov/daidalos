---
note_id: 20261022215005
created: 2026-10-22
language: en
type: note
subtype: concept-detail
retention: active
concept: "[[tla-toolkit]]"
status: wip
authorship: agent
assistant: claude
source_refs: []
fpf_patterns:  - "C.11"
---
# Counterexamples

This note settles what daidalos does with the evidence a violated check
leaves behind, as far as the owner has not reserved the decision. The
options and the preference are laid out in
[[how-the-tool-keeps-derives-or-compares-counterexamples]] (OQ-00001); that
question is **Open** and nothing here decides it. What the tool must support
whichever way the owner decides is a **Proposal**.

## What exists

apme keeps 34 packages under `tla-models/counterexamples/<id>.json`, one
per rival and finding, protobuf JSON with the run record on one line per
field and one trace state per line; a pass of a kept kind compares the fresh
text byte for byte and fails on a difference; only `--update-packages`
writes. Witnesses and probes are not kept; `tlam trace` shows any check's
trace on demand. nomos keeps nothing: TLC's state directory and trace
modules are gitignored, and the confirmation of a violation is the exact
message in the log of the run that CI saw. The devbox prototype keeps a
recording or counterexample attached to a finding next to the report, never
edited, and declares a typed ITF contract with conformance vectors.

## What the tool supports

- **A run record for every check**, kept or not: id, kind, declared and
  observed outcome, the violated property, the tool's banner and digest,
  the flags, the state counts and depth, no times. This is apme's
  `results.json` row generalised; it is the unit of the migration
  comparison ([[migration-of-apme-and-nomos]]).
- **A canonical trace form**, declared in protobuf, into which both TLC's
  printed trace and Apalache's ITF are converted: states numbered from one,
  an action name where the tool gives one, the full first state and the
  changed variables after, values in one canonical layout so that TLC's
  print order is not a difference. The devbox ITF contract and apme's
  `counterexample.proto` are the two inputs; the canonical form is needed
  under every rival of OQ-00001 except (d), and it is what lets a TLC and an
  Apalache counterexample of the same check be compared at all.
- **A keep policy per directory** in the manifest: `full` (compare the
  canonical trace byte for byte), `digest` (keep the run record and a digest
  of the canonical trace, derive the trace on demand), `none` (keep nothing,
  confirm by the run record). The default for a new directory is what the
  owner decides in OQ-00001; apme's directory says `full` with its present
  packages until the owner answers apme's OQ-00032.
- **One writer.** A package is written only by an explicit flag on the
  check command, in a commit of its own, as apme's gate rules require; the
  tool never rewrites a package as a side effect of a run.
- **Derivation on demand.** A `trace` command runs one check and prints its
  trace in the canonical form, for any kind, as `tlam trace` does; under the
  `digest` policy CI attaches the derived trace to the run as an artefact.

## Evidence

- apme `internal/tlamodels/counterexample/counterexample.go` lines 26–157
  and `proto/apme/tlamodels/v1/counterexample.proto` at `32563c1`.
- apme `docs/open_questions/whether-a-counterexamples-trace-is-kept-or-derived.md`
  at `32563c1`: the four rivals and the cost of rival (a).
- nomos `tla/.gitignore` and `tla/scripts/run-models.sh` lines 78–110 at
  `73ce4f8`.
- devbox-setup `roles/devbox/files/dot_ai/skills/tla-plus/proto/apalache/itf/v1/itf.proto`
  and `itf_vectors.txtpb`, read 2026-10-22.
