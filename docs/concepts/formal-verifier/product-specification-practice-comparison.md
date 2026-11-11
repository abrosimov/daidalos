---
note_id: "20261031150000003"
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
  - "abrosimov/apme master 8f3a049"
  - "abrosimov/nomos 51455e1"
  - "abrosimov/devbox-setup e098863"
  - "tlaplus/Examples master, fetched 2026-10-31"
fpf_patterns: []
---
# Product specification — existing practice, feature by feature

This note compares how apme, nomos, the devbox prototype and
`tlaplus/Examples` lay out and run a model, and states for each feature what
the standard of [[formal-verifier]] takes. It is the provenance behind
[[product-specification-model-directory]]. Editions and paths are in
[[product-specification-research]].

"Take" means: **adopt** (as the source has it), **extend** (adopt and add),
**new** (no source has it), **not adopted** (with the reason).

## Layout and manifest

| Feature | apme | nomos | devbox prototype | tlaplus/Examples | The standard takes |
|---|---|---|---|---|---|
| Unit of a model | one directory `tla-models/` for the whole repository | one directory per model under `tla/` | one directory per spec (implied) | one directory per specification under `specifications/` | **adopt** one directory per model (nomos, Examples); apme's directory is one model |
| Manifest file | `catalogue.txtpb` plus `pins.txtpb` | `manifest.txtpb` | none (`model_report.md` by hand) | `manifest.json` | **adopt** `manifest.txtpb` (nomos name, Examples placement); pins move to the toolkit |
| Manifest format | text protobuf with `proto-file` header, `txtpbfmt` | text protobuf, `buf convert` round trip | — | JSON with a JSON Schema | **adopt** text protobuf (owner's decision; apme and nomos agree) |
| Modules listed | implicit (every `.tla` under the tree is parsed) | implicit (`<model>.tla`, `module` per variant) | by naming convention | `modules[].path` | **adopt** Examples' explicit list, **extend** with a role per module |
| Module roles | by directory: `spec/`, `configs/`, `kernel/`, `probes/` | main module, witness module | `<Spec>`, `MC<Spec>`, `Apa<Spec>`, `Trace<Spec>` | none | **new** role field (specification, model-checking entry, Apalache entry, proof, probe) replacing directory and name conventions |
| PlusCal marked | not used | detected by `(* --algorithm ` | translated by hand | `features: ["pluscal"]` | **adopt** Examples' declared feature, **extend** with nomos's detection as a consistency rule |
| Proofs | not used (TLAPS held) | not used | `tlapm Spec.tla` | `proof {maxRuntimeMinutes}` on a module | **extend** Examples: a proof is a check with tool TLAPS and a time limit |
| Configurations | rendered from `base` chains and per-check constants; 157 rendered | one `.cfg` per variant on disk | `.cfg` on disk | `models[].path` to a `.cfg` | **adopt** configuration files on disk; apme's inheritance **not adopted** in the first version (see [[D-017-a-check-names-a-configuration-file-on-disk]]) |
| Declared configs equal files on disk | n/a | checked both ways (`§configs`) | — | `check_manifest_files.py` | **adopt** as a validation rule |
| Check identity | `id`, dotted | the configuration file name | — | the configuration path | **adopt** apme's `id` |
| Tool per check | `tool` (`tlc`, `apalache`) | TLC only | by file | by `mode` (`symbolic` = Apalache) | **extend** apme: SANY, TLC, PlusCal translator, Apalache, TLAPS |
| Mode per check | implied by tool | `checks: safety`, `liveness` | — | `exhaustive search`, `generate`, `symbolic`, `simulate {traceCount}` | **extend** Examples: per tool, the owner's modes (TLC exhaustive, simulate, coverage; Apalache typecheck, check, simulate, test; TLAPS prove; SANY parse) |
| Expected outcome | `expect` (`holds`, `invariant`, `deadlock`, `temporal`) | `expected_violation`, `*_expected_violation` in `checks` | — | `result` (`success`, five failure classes, `unknown`) | **extend** apme's `expect` with Examples' `assumption failure` and a proof outcome; `unknown` **not adopted** (every check declares its outcome) |
| Property that must fail | `violates` | `expected_violation` | — | none | **adopt** apme's `violates`, required for every expected violation |
| Why a check must fail | `kind` (`contrast`, `finding`, `witness`, `probe`) | `purpose` (`TRACE_WITNESS`), relation `EXPLORES`, `notes` | — | none | **adopt** apme's `kind`; nomos's trace witness maps to `witness` |
| Claim in prose | `claim` | `notes`, relation `subject` and `qualification` | report prose | none | **adopt** apme's `claim` |
| Constructs covered | `construct` entries, `constructs` per check; `verify` fails on an uncovered construct | none | coverage table of `INV` ids | none | **adopt** apme's constructs, optional |
| Held and active | none (the decision on layers marks TLAPS "held") | `status` `ACTIVE` or `HELD`, with rules on relations | none | none | **adopt** nomos at model level (see [[D-019-held-and-active-are-declared-per-model]]) |
| Assumptions and qualification | in decision notes | `assumptions`, `qualification` | in the report | none | **adopt** nomos |
| Links to notes | comment anchors `ariadne-kadmou[...]` above checks; `covers` with vault handles | `spec_doc`, `references` as repository paths; typed `relations` with `claim_refs` | `evidences` anchor above each property | `sources` (URLs) | **adopt** apme's comment anchors, **extend** with a `notes` list of `kadmos://` references; handles and paths **not adopted** (see [[D-020-models-link-to-notes-by-code-anchor]]) |
| Contract versioning | the commit | `spec_version_source`, `reviewed_against_spec_version`, `contract_profile`, `semantic_contract` | — | none | **not adopted**: nomos-specific; a kadmos note's body is immutable, so a reference already names an edition |
| Obligations | none | `obligations` (id, summary) | — | none | **not adopted**: they are claims about the design and belong in notes, linked by anchor |
| Properties listed in the manifest | per check, rendered into the configuration | `properties {safety liveness}`, diffed by hand against the configurations (`§property`) | — | none | **not adopted**: the configuration is the single source; validation checks `violates` against it, which removes the trap nomos records |
| Dependencies on other models | none | `source_dependencies`, repository-relative paths | — | none | **adopt** nomos, paths relative to the manifest, inside the mount |
| Libraries | standard modules only, by choice | standard modules only | Community Modules jar on the classpath | Community Modules, Apalache and TLAPS libraries passed to `parse_modules.py` | **new** `libraries` by registry name (see [[product-specification-libraries]]) |
| Recorded state counts | in the results record only | none | in the report | `distinctStates`, `totalStates`, `stateDepth`, compared in CI | **not adopted**: no stated need; the results record keeps the counts |
| Runtime per check | `timeout` seconds (900 default) | none | budgets in the skill | `runtime` as a recorded duration | **adopt** apme's `timeout`; a timeout is inconclusive, never a pass |
| Workers, heap, deadlock | `workers`, `heap`, `deadlock` with `deadlock_reason` | `NOMOS_TLC_WORKERS`; deadlock per configuration (`§deadlock`) | `-workers auto` | `workers` | **adopt** apme |
| Simulation parameters | none | none | `-simulate num=… -depth …` | `simulate {traceCount}` | **extend** Examples: traces, depth and seed |
| `dot` state graph | none | none | `-dump dot` | none | **new** per-check request to write the graph |

## Evidence kept

| Feature | apme | nomos | devbox prototype | tlaplus/Examples | The standard takes |
|---|---|---|---|---|---|
| Counterexample trace | kept in `counterexamples/<id>.json`, compared byte for byte; OQ-00032 open | derived; `*_TTrace_*` ignored | not in git unless attached to a finding | not kept | **new** per-model policy with no default (see [[D-021-each-model-declares-its-counterexample-policy]]) |
| Format of a kept trace | protobuf JSON (`counterexample.proto`) | — | ITF proto as a converter target | — | **adopt** apme's package |
| Record of a run | `results.json` (protobuf JSON, no times) | CI log | `model_report.md` | CI log | **adopt** apme's record |

## Running

| Feature | apme | nomos | devbox prototype | tlaplus/Examples | The standard takes |
|---|---|---|---|---|---|
| Runner | Go (`tlam`, Kong) | shell and Python | commands in the skill | Python scripts | **adopt** apme's Go and Kong (owner's decision) |
| Tools fetched | by the runner into `.tools/`, sha256 pinned | `task tla:setup`, sha256 pinned | Ansible on the host | `wget` of `latest` and `rolling` | **new** in the image, pinned and verified at build |
| Parse | `tlam parse` | inside each run | `tla2sany.SANY` | `parse_modules.py` | **adopt** |
| PlusCal current | n/a | regenerate and `cmp` | — | `translate_pluscal.py`, results discarded | **adopt** nomos's byte comparison |
| Outcome judged | parsed from TLC `-tool` output and Apalache exit codes | grep for the exact TLC message | by reading | TLC exit code mapped to a class | **extend** apme: class and violated property both |
| A required violation that does not occur | a deviation | fails the gate | — | a mismatch of `result` | **adopt** |

## The one gap for migration

Every apme check and every nomos variant has a home in the manifest except
apme's constant inheritance: apme's checks are written as a `base` and
overrides, and the first manifest version holds configurations on disk.
apme's `tlam render` already writes every rendered configuration to
`.build/cfg/`, so a migration can commit those files; whether the standard
later grows inheritance is a decision for that migration, not for this
product.
