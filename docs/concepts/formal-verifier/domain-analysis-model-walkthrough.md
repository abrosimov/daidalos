---
note_id: "20261031180000003"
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
  - "abrosimov/apme master 8f3a049, tla-models/catalogue.txtpb lines 1690-1900 and 2554-2820, tla-models/README.md, tla-models/configs/"
  - "abrosimov/nomos 51455e1, tla/bounded_call/, tla/process_hosting/manifest.txtpb, tla/scripts/, scripts/hosting_vectors.py, Taskfile.yml"
fpf_patterns: []
---
# Domain analysis — two real models walked through the manifest

This facet of [[domain-analysis]] takes real models and writes each of their
checks into the manifest of [[product-specification-model-directory]] under
the rules of [[product-specification-model-rules]]. Every field or practice
that does not fit is recorded with its consequence. The specification claims
one migration gap, constant inheritance
([[product-specification-practice-comparison]]); the walk-through confirms
it and finds six more (G2 to G7).

## The models chosen

- **apme, layer J1 (journal and recovery)** — 12 TLC checks under base
  `durable` (5 `holds`, 3 contrasts, 4 witnesses; 3 kept packages), plus
  the **Apalache kernel `kernel.L`** — 22 checks (2 bounded, 17 induction
  steps, 3 contrasts). Together they exercise both tools apme uses.
- **nomos, `bounded_call`** — an active model with 6 variants, 2 of them
  expected violations, no PlusCal; and **`process_hosting`** for the
  features `bounded_call` lacks: 4 source dependencies, a witness module and
  23 trace-witness variants.

## apme J1 and the kernel, field by field

| apme field | Manifest field | Fits? | Note |
|---|---|---|---|
| `id` (`journal.J1.rival.write-behind-twice`) | `id` | yes | — |
| `tool: "tlc"` / `"apalache"` | `tool` | yes | — |
| `base: "durable"` with `extends` chain `durable` → `L1` → … → `vm` | none | **G1** | each J1 check needs its own `.cfg` holding the merged constants: 53 in `vm` alone, overridden per check |
| `constants` incl. `"<- MCNodes"` | in the `.cfg` | yes | `<-` substitution is valid configuration syntax |
| `spec: "Spec"` / `"Fair"` | `SPECIFICATION` in the `.cfg` | yes | — |
| `invariants`, `properties`, including an explicitly empty `properties {}` | in the `.cfg` | yes | an empty list is simply no `PROPERTY` line |
| `module` implied by the base (`MC_<id>` in `configs/`) | `module` | **G2** | `configs/MC_C1.tla` `EXTENDS WorkflowVM`, which lives in `spec/`; all 20 MC modules in `configs/` extend `WorkflowVM` or `CriticalPath` from `spec/` |
| `expect: "invariant"` + `violates` + `kind` | `expect`, `violates`, `kind` | yes | — |
| `expect: "temporal"` | property violated | yes under the 1.8.0 pin | under 1.7.4 TLC does not name the property ([[domain-analysis-verifier-behaviour]]) |
| `covers: ["D-00038", "OQ-00028"]` | none per check | **G3** | 120 of 179 checks carry 211 handles (165 decisions, 46 open questions); the manifest has `notes` at model level only, and R27 forbids handles |
| comment anchors above 10 checks | comment anchors | yes | apme's anchors carry a message after the bracket, as kadmos allows |
| `constructs` per check; model-level `construct` list | `constructs` | partly, **G4** | the field exists, but no rule makes a run fail when a construct has no holding check, which is a criterion of apme's `verify` (`tla-models/README.md`) |
| `deadlock`, `deadlock_reason` | `deadlock` | **G6** | for TLC the setting can also live in the `.cfg`; two sources (see nomos) |
| `timeout: 1800` (kernel), default 900 | `timeout` | yes | `kernel.L.step.FailedIsOver` took 2,263 s (PC-00011), above its own 1,800 s; out of scope here |
| `workers`, `heap` | `workers`, `heap` | yes | — |
| `apalache { init next inv length cinit }` | `apalache` | yes | `kernel.L.step.*` list one invariant each; a later single run with 17 invariants would not be judgeable by name ([[REQ-00031-check-with-apalache-naming-a-violation-only-when-the-report-identifies-it]]) |
| kept packages, 34 = 20 contrasts + 14 findings | `counterexamples` policy | yes | the policy applies per kind, which REQ-00021 already says |
| `claim` | `claim` | yes | — |

## nomos `bounded_call` and `process_hosting`, field by field

| nomos field | Manifest field | Fits? | Note |
|---|---|---|---|
| `model`, `status`, `qualification`, `assumptions` | same | yes | — |
| `spec_doc`, `spec_version_source`, `reviewed_against_spec_version`, `contract_profile` | none | **G5** | nomos has no kadmos vault (no `.vault-root`); its links are repository paths, which R27 forbids, so they are lost |
| `references` (repository paths) | `notes` | **G5** | `notes` takes only `kadmos://` references |
| `properties { safety liveness }` | none (the `.cfg`) | yes, by design | D-017's choice; removes nomos's `§property` trap |
| `obligations` | none | yes, by design | not adopted, as the comparison facet says |
| `relations` with `claim_refs: "C12"` | anchors | **G5** | `claim_refs` name claims inside nomos's documents, not notes |
| `variants.config` | `config` | yes | — |
| `variants.checks: ["safety", "liveness"]` on one `.cfg` | one check, `expect: HOLDS` | yes | nomos runs one TLC process per configuration (`run-models.sh`) |
| `expected_violation` + `checks: "safety_expected_violation"` (45 in the repository) or `liveness_expected_violation` (2) | `expect`, `violates` | yes | — |
| (no kind) | `kind` | needs a judgement | each expected violation must be given `contrast`, `finding`, `witness` or `probe` at migration; "rejected implementation mutation" reads as `contrast` |
| `CHECK_DEADLOCK FALSE` in 92 of 106 configurations | `deadlock` + reason | **G6** | the reason sits in the configuration's comments or in `assumptions` prose; the manifest field would duplicate the `.cfg` |
| `policy`, `ttl` on variants (6 and 1 uses) | none | not covered | nomos-specific labels; the comparison facet does not mention them; no loss for judging |
| `purpose: VARIANT_PURPOSE_TRACE_WITNESS`, `module: "ProcessHostingWitness"`, `witness_operator`, `scenario` | `kind: witness`, `module`, `violates` | mostly | `scenario` has no field; it is nomos's key into its vectors |
| the witness traces of the 23 variants | none | **G7** | not run by nomos's model gate (`run-models.sh` skips them); `scripts/hosting_vectors.py` reruns them with `-dumpTrace json` and compares canonical JSON with `vectors/process_hosting.json`; the standard has no way to export a derived trace in a stated form |
| `source_dependencies: "tla/hosting_lifecycle/HostingLifecycle.tla"` (repository-relative) | `source_dependencies` relative to the manifest | yes, rewritten | `../hosting_lifecycle/HostingLifecycle.tla`; the mount must include the parent ([[REQ-00036-resolve-modules-across-listed-directories-and-dependencies]]) |
| four directories with modules and a README but no manifest (`boundary_admission`, `boundary_diagnostics`, `hosting_lifecycle`, `response_lifecycle`) | none | yes | under R1 they are not models; their modules are parsed only through the model that depends on them |
| PlusCal in 4 models, `(* --algorithm` detection | `module.pluscal` | yes | — |

## The gaps

- **G1 — constant inheritance.** Already stated by the specification
  ([[D-017-a-check-names-a-configuration-file-on-disk]]). Confirmed: the J1
  layer alone would commit 12 configurations of about 55 constants each.
- **G2 — modules in several directories must resolve each other.** D-016
  makes any arrangement valid, but SANY resolves `EXTENDS` from the working
  directory, the module's directory and the library path only. apme's
  `configs/` extend `spec/`; nomos stages every dependency flat and refuses
  file-name collisions (`hosting_vectors.py`, `stage_sources`). Handled by
  [[REQ-00036-resolve-modules-across-listed-directories-and-dependencies]].
- **G3 — per-check references.** apme's `covers` say what each check bears
  on, including open questions a finding names (R8 defines a finding by that
  open question, but no field carries it). Turning them into `evidences`
  anchors overstates 46 of them. Handled by
  [[D-032-model-links-follow-the-repositorys-documentation-form]] (per-check
  `notes`).
- **G4 — construct coverage is not a rule.** Handled by
  [[REQ-00035-report-constructs-no-holding-check-establishes]].
- **G5 — repositories without a kadmos vault.** nomos, and Petra's
  repository, cannot use R25 to R28. Handled by D-032.
- **G6 — two sources for TLC deadlock checking.** Handled by
  [[D-033-a-tlc-checks-deadlock-setting-lives-in-its-configuration]].
- **G7 — derived witness traces consumed outside the model.** nomos's
  hosting vectors depend on a trace format the standard does not fix.
  Recorded for the migration horizon; REQ-00021's "writes each trace under
  `.build/`" should name its format before nomos moves.

## Other observations

- **R3 and generated files.** R3 requires every `.tla` in the directory to
  be named, outside the reserved directories. A pass-through TLC run that
  finds a violation writes `<Spec>_TTrace_<n>.tla` beside the module (the
  nomos working copy holds dozens), so R3 must exclude R5's generated
  patterns or validation fails after any red pass-through run.
- **The research facet's count.** [[product-specification-research]] says
  fourteen nomos model directories each have a `manifest.txtpb`; ten do.
- **nomos's gate does not run witness variants**, which is consistent with
  D-019 only because their traces are checked by the vector job. A migrated
  nomos running every check, as D-008 requires, would run all 23.

## Evidence

- apme `master` `8f3a049`, snapshot `/tmp/claude-501/sources/apme/`:
  `tla-models/catalogue.txtpb` (179 checks, 32 bases, 120 `covers` lines;
  J1 at lines 1729-1893; kernel at 2554-2820; `vm` base with 53 constants),
  `tla-models/README.md`, `tla-models/configs/*.tla` and
  `tla-models/probes/*.tla` (`EXTENDS` lines counted), `tla-models/counterexamples/`
  (34 files), `proto/apme/tlamodels/v1/catalogue.proto`,
  `docs/problem-cards/PC-00011/`.
- nomos `51455e1` (2026-10-30), `/Users/kirillabrosimov/Projects/nomos/base`:
  `proto/nomos/tla/v1/model_manifest.proto`, `tla/bounded_call/manifest.txtpb`
  and its six `.cfg` files, `tla/process_hosting/manifest.txtpb` (58
  variants, 23 trace witnesses, lines 880-895 for dependencies),
  `tla/scripts/run-models.sh`, `tla/scripts/validate-models.py:140-215`,
  `scripts/hosting_vectors.py`, `Taskfile.yml` (`hosting:vectors:check`),
  `git ls-files tla` (ten manifests), counts of `checks:` values and of
  `CHECK_DEADLOCK FALSE` over `tla/*/*.cfg`; no `.vault-root` at the
  repository root.
