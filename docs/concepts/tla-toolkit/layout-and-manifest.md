---
note_id: 20261022215002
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
fpf_patterns:
  - "NOT.1"
  - "C.22.2"
---
# The layout and manifest standard

This note settles what a model directory looks like and what its manifest
declares, as a **Proposal**; that the tool sets such a standard, adopts
practice where it exists and declares the manifest in protobuf is
**Agreed** ([[the-tool-works-on-a-directory-and-sets-the-standard-for-its-layout]],
[[every-data-format-is-declared-in-protobuf]]). The entity is
[[the-layout-and-manifest-standard]].

## Feature by feature

Four practices compared. "apme" is `tla-models/` and `tlam` at `32563c1`;
"nomos" is `tla/` at `73ce4f8`; "devbox" is the `tla-plus` skill and the
`formal_model_writer` agent; "outside" is `tlaplus/Examples` and the tools'
own conventions, fetched 2026-10-22.

| Feature | apme | nomos | devbox | outside |
| --- | --- | --- | --- | --- |
| Unit described | one catalogue per directory, 179 checks over 34 modules | one manifest per model directory, one module each | none; a README with every command | one `manifest.json` per specification directory |
| Format | text protobuf, `apme.tlamodels.v1`, formatted by `txtpbfmt` | text protobuf, `nomos.tla.v1`, canonical round trip checked by `buf convert` | none (an ITF contract in protobuf only) | JSON under `manifest-schema.json`, `additionalProperties: false` |
| Modules | `spec/`, `configs/`, `kernel/`, `probes/`; `module` per base or check | `model` names the one module | naming: `<Spec>`, `MC<Spec>`, `Apa<Spec>`, `Trace<Spec>` | `modules[].path`, `features` (`pluscal`, `action composition`), `proof.maxRuntimeMinutes` |
| Configurations | rendered from the catalogue: bases with inheritance, constants as literals or `<- Op`, invariants, properties | `.cfg` files on disk, each declared as a variant, both directions checked | `.cfg` by hand; `CInit` for Apalache | `models[].path` to a `.cfg` whose name starts with the module's |
| Tool and mode | `tool` tlc or apalache; Apalache option table (`init`, `next`, `inv`, `length`, `cinit`) | TLC only, implicit | the ladder: TLC small, Apalache bounded, inductive invariant, TLAPS, trace validation | `mode`: exhaustive search, generate, symbolic, `simulate{traceCount}` |
| Expected outcome | `expect` holds, invariant, deadlock, temporal; `violates` names the property | `expected_violation`, one property per lane, confirmed by TLC's exact message | none declared; holds or violated after the run | `result`: success, assumption, deadlock, safety or liveness failure, unknown |
| Kind of claim | property, contrast (rival), finding, witness, probe | `checks`: safety, liveness, `*_expected_violation` | triage classes after the fact: spec error, abstraction, environment, design flaw | none |
| Held and active | none; everything runs | `status` ACTIVE or HELD; attestation against the spec version on active only | none | `.ciignore` |
| Kept evidence | packages for contrasts and findings, protobuf JSON, compared byte for byte; `results.json` per run | nothing; states and traces ignored | a recording attached to a finding, never edited; typed ITF contract with vectors | `distinctStates`, `totalStates`, `stateDepth`, `runtime` written back into the manifest |
| Links to notes | `covers` handles; code anchors as comments in the catalogue and the modules | `relations` (VERIFIES, ASSUMES, SCOPED_BY, EXPLORES) with `claim_refs`, `spec_doc`, `references` | code anchor on the line above each property | `sources`, `authors` |
| PlusCal | not used | in the module; regenerated and compared byte for byte | translated when the ladder says | `features: pluscal`; translated in CI with no currency check; `pcal.trans` writes CRC-32 checksums into the BEGIN TRANSLATION line |
| Pins | `pins.txtpb`: version, url, sha256, banner; TLC 1.7.4, Apalache 0.62.4 | `tla2tools.env`: version, build calver, url, sha256; the rolling 1.8.0 asset | GitHub asset digest for four tools, tlapm included | nightly `tla2tools.jar` unpinned; Apalache `latest` |
| Budgets | `timeout`, `workers`, `heap` per check; a kept kind runs with one worker | `WORKERS` for the whole run; a lane over a minute is a checklist violation | thirty minutes or fifty million states | `runtime` recorded; 60 s cap for TLC, 120 s for Apalache in CI; `workers` |
| Deadlock | `deadlock` check or ignore, with a reason | TLC's default; `CHECK_DEADLOCK FALSE` in the `.cfg` with a comment | `-deadlock` | not in the manifest |
| Simulation, coverage, graphs | none | none | `-simulate num= -depth`, `-coverage 1`, `-dump dot` as commands | `simulate` and `generate` modes; `-dump dot` options `colorize`, `actionlabels`, `constrained`, `snapshot`, `stuttering` |
| TLAPS | held | none | last rung of the ladder | `proof.maxRuntimeMinutes`; `tlapm --strict` under a timeout |
| Validation against disk | module exists; every name defined; every constant of the closure assigned | configurations both directions; handle regex; relations typed | none | every `.tla` and `.cfg` in exactly one manifest; features by tree-sitter; schema |
| CI | two tiers: pull request cheap, weekly full; snapshot; path filters | one job, every lane | none | prelude plus a three-OS matrix; small models fully, large ones smoke-tested, proofs under five minutes |

## The directory

Flat by default, as nomos, devbox and `tlaplus/Examples` lay it out, with
subdirectories allowed and declared, as apme uses them:

```text
<directory>/
  daidalos.txtpb           the manifest (daidalos.model.v1.Manifest)
  pins.txtpb               the tool pins, or a reference to a shared one
  <Spec>.tla               a specification module
  MC<Spec>.tla, MC<Spec>.cfg   a TLC model module and its configuration
  Apa<Spec>.tla            an Apalache entry with CInit, when needed
  evidence/<check-id>.json kept packages under the directory's policy
  .daidalos/               ignored: tools, rendered configurations, run records
```

The names `MC<Spec>` and a `.cfg` prefixed by its module's name are
`tlaplus/Examples` practice and TLC's own default (`MC` as the bundled
model basename, `<Spec>.cfg` beside the module); `Apa<Spec>` is the devbox
convention, kept because Apalache's entry module extends `Apalache`, which
SANY cannot resolve, so it must stay out of TLC's files. apme's `spec/`,
`configs/`, `kernel/`, `probes/` remain valid: a module's path is a field.

## The manifest

One message, `daidalos.model.v1.Manifest`, in text protobuf. The fields and
where each came from:

| Field | Origin |
| --- | --- |
| `model.name`, `model.description` | nomos `model`; `tlaplus/Examples` |
| `model.status` HELD or ACTIVE | nomos `ModelStatus`; `.ciignore` is the outside analogue |
| `model.attestation` (spec version source and reviewed version) | nomos `spec_version_source`, `reviewed_against_spec_version`, carried as data |
| `modules[].path`, `.role` (spec, model, kernel, probe, trace), `.features` (pluscal, apalache, proof) | apme's four directories; `tlaplus/Examples` `modules[]` and `features`; devbox naming |
| `libraries[]` (registry names the directory uses) | the owner's decision on a registry; `tlaplus/Examples` classpath order |
| `bases{}` with `extends`, `module`, `spec`, `constants`, `invariants`, `properties`, `workers`, `deadlock`, `timeout`, `heap` | apme `Base`, unchanged |
| `checks[].id` | apme `Check.id`, dotted |
| `checks[].tool` SANY, TLC, APALACHE, TLAPS | apme `tool`, extended by the owner's tool list |
| `checks[].mode` exhaustive, simulate, generate, bounded, induction base, induction step, typecheck, prove | `tlaplus/Examples` `mode`; the Apalache ladder of devbox; apme's `length 0` and `length 1` induction checks |
| `checks[].base`, `.module`, `.config` (a `.cfg` on disk) or `.rendered` (constants, invariants, properties, spec) | apme bases and rendering; nomos and `tlaplus/Examples` configurations on disk; both allowed, one per check |
| `checks[].expect.outcome` holds, invariant, deadlock, temporal, assumption; `.violates` | apme `expect` and `violates`; `assumption` from TLC's exit code 10 and `tlaplus/Examples` `result` |
| `checks[].kind` property, rival, finding, witness, probe | apme `kind`, with apme's two names for one kind resolved to `rival` as its gate rules say |
| `checks[].tier` cheap or full | the owner's two tiers; apme D-00064 |
| `checks[].timeout`, `.workers`, `.heap`, `.deadlock`, `.deadlock_reason` | apme `Check`; `tlaplus/Examples` `workers` |
| `checks[].apalache` (init, next, inv, length, cinit, features, tuning) | apme `Apalache`; the Apalache manual's `check` options |
| `checks[].simulate` (num, depth, seed), `.coverage`, `.graph` (dot options) | TLC's `-simulate`, `-coverage`, `-dump dot`; devbox § 5 |
| `checks[].prove` (methods, stretch, threads) | `tlapm` options; `tlaplus/Examples` `proof` |
| `checks[].claim` | apme `claim` |
| `checks[].covers[]` as `kadmos://` references | apme `covers` handles, made resolvable through Kadmos's cross-instance references |
| `checks[].relations[]` (kind, claim_refs, subject, qualification) | nomos `AssuranceRelation`, carried as data the tool does not interpret |
| `checks[].constructs[]` and `constructs[]` (name, claim) | apme `Construct` and `Check.constructs`; the uncovered-construct check of `verify` |
| `evidence.policy` full, digest, none; `evidence.dir` | apme packages; nomos keeping nothing; [[counterexamples]] |
| `recorded[]` per check: states, depth, runtime | `tlaplus/Examples` `distinctStates`, `totalStates`, `stateDepth`, `runtime`; apme `results.json`; written back only by an explicit command |

Fields with no origin outside this plan: `tier`, which the owner's CI
decision requires, and `evidence.policy`, which the owner's reservation of
the counterexample question requires. Everything else is adopted or
extended.

## What the validator checks

The union of the three practices that validate: apme's closure of
constants and definedness of names; nomos's configurations in both
directions and canonical round trip; `tlaplus/Examples`' every module and
configuration in exactly one manifest and `pluscal` detected where an
algorithm exists. Added for [[a-check-that-passes-for-the-wrong-reason]]:
every property and invariant a check declares is one the configuration it
runs actually names, in both directions. What is taken on trust is
written in the manifest's header comment, as nomos's cross-artefact note
asks.

## Evidence

- apme `proto/apme/tlamodels/v1/catalogue.proto`, `pins.proto`,
  `counterexample.proto`, `results.proto` and `tla-models/catalogue.txtpb`
  lines 4–17 at `32563c1`.
- nomos `proto/nomos/tla/v1/model_manifest.proto`, the four
  `tla/*/manifest.txtpb`, `tla/scripts/validate-models.sh` at `73ce4f8`.
- devbox-setup `skills/tla-plus/SKILL.md` § 2–§ 8 and
  `proto/apalache/itf/v1/itf.proto`.
- `tlaplus/Examples` `manifest-schema.json`, `specifications/Paxos/manifest.json`,
  `.github/scripts/tla_utils.py`, `check_manifest_files.py`,
  `check_manifest_features.py`, `CONTRIBUTING.md`, fetched 2026-10-22.
- `tlaplus/tlaplus` `src/tlc2/output/EC.java` (exit codes 0, 10–14, 75–77,
  150–153, 255), `src/pcal/Validator.java` (CRC-32 checksums),
  `src/util/TLAConstants.java` (`MC`, `.cfg`), fetched 2026-10-22.
