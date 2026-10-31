---
note_id: "20261031200000006"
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
  - "the product specification of formal-verifier, product-specification-model-directory.md (2026-10-31)"
  - "abrosimov/apme master 8f3a049, proto/apme/tlamodels/v1/catalogue.proto"
fpf_patterns: []
---
# Domain model — system design bridge

This facet of [[domain-model]] says what the manifest schema, the
entrypoint, the build pipeline and the directory layout are in terms of the
model, and lists, field by field, where the model differs from the manifest
drafted in [[product-specification-model-directory]] as corrected by the
analysis. It is advisory: field spellings and package layout are the
engineers'. No `.proto` is written here.

## Contexts to deployables

| Bounded context | Subdomain | Deployable | Communication | Data store |
|---|---|---|---|---|
| Model Definition | Core | package of the entrypoint binary; owns the `<name>.model.v1` schema | in-process calls | `manifest.txtpb` (text protobuf, edited by people) |
| Judging | Core | package of the entrypoint binary; owns the run-record schema | in-process calls into Tool Execution | run record and derived traces under `.build/` (protobuf JSON); kept counterexamples under `counterexamples/` |
| Tool Execution | Supporting | package of the entrypoint binary (PID 1) | child processes, signals | none; reads pins and registry baked into the image |
| Toolchain Supply | Supporting | the build pipeline: a Go build program run by Task and the release workflow | files and the registry API | `pins.txtpb`, the registry file (text protobuf); the mirror (this repository's releases); GHCR |

Domain events are not messages: each is a line on standard error, a field
of the run record or a line of the release notes (DM-12 of
[[domain-model]]). No event store, queue or database is implied by the
model.

## The entrypoint's commands, as model commands

| Command line (spelling the engineers') | Model command | Context |
|---|---|---|
| `<verifier> <args…>` (`sany`, `tlc`, `pcal`, `apalache`, `tlapm`) | RunVerifier | Tool Execution |
| `validate` | ValidateDirectory | Model Definition |
| `list [patterns]` | ListChecks | Model Definition |
| `check <patterns>` | RunChecks | Judging |
| `check <patterns> --update-kept` | UpdateKeptCounterexamples | Judging |
| `tools [--json]` | ReportTools | Tool Execution |
| `template <dir>` | CopyTemplate | Model Definition |
| no argument, or an unknown first argument | RunVerifier refused (usage) | Tool Execution |

## The directory layout, as model elements

| Path | Model element |
|---|---|
| `<model>/` | the Model aggregate's boundary on disk; its path is the Manifest's identity |
| `manifest.txtpb` | the Manifest, serialised |
| `README.md` | outside the model (rule R2 is guidance, not checked) |
| modules and configurations, at any listed path | the files ModuleDeclarations and ConfigurationRefs name; DirectoryListing is checked against them ([[INV-00017-the-manifest-and-the-directory-name-the-same-files]]) |
| `counterexamples/<check id>.json` | one KeptCounterexample each |
| `.build/` | the scratch directory: RunEnvironment's home and temporary directory, the SourceSnapshot, the RunRecord, derived traces, `dot` files, tool metadata |

## Files baked into the image, as model elements

| File | Model element | Reader |
|---|---|---|
| `pins.txtpb` | PinSet | Tool Execution (pin check before a start), ReportTools, the later CLI |
| the registry file | LibraryRegistry | Model Definition (resolution), Tool Execution (search paths) |
| the template directory | a Model | CopyTemplate |
| the empty Apalache configuration | an InjectedDefault's value | Tool Execution |

## The manifest, field by field

"Draft" is the manifest of [[product-specification-model-directory]];
"corrected" are the changes the analysis' successors already make. The last
column says whether the model keeps the field, changes it, adds it, or does
not justify it.

### Model-level fields

| Draft field | Model element | Verdict |
|---|---|---|
| `model` | Manifest.name (ModelName) | kept |
| `status` | ModelStatus | kept |
| `qualification` | Qualification | kept, required |
| `assumptions` | Assumption list | kept; prose for readers, no rule reads it |
| `notes` | NoteReference list: `kadmos://`, path or URL | corrected by [[D-032-model-links-follow-the-repositorys-documentation-form]]; the form is read from syntax (DM-9) |
| `libraries` | LibraryName list, resolved in the Registry | kept ([[D-034-the-registry-states-which-tools-each-library-serves]]) |
| `source_dependencies` | SourceDependency list, inside the mount | kept |
| `counterexamples` | CounterexamplePolicy, required when any check expects a violation | kept; `KEPT_CANONICAL` and `RECORD_AND_DIGEST` are declared and refused ([[D-021-each-model-declares-its-counterexample-policy]]) |
| `constructs` | Construct list (name, claim) | kept |
| `module` `{path, role, pluscal}` | ModuleDeclaration `{path, pluscal}` | **`role` not justified**: no rule or invariant reads it ([[D-037-a-module-declaration-carries-a-path-and-the-pluscal-flag-only]]) |
| `check` | Check entity | kept |

### Check fields

| Draft field | Model element | Verdict |
|---|---|---|
| `id` | CheckId | kept |
| `tool` | Tool | kept |
| `mode` | Mode, one of its tool's ([[INV-00026-a-check-is-well-formed-for-its-tool-and-mode]]) | kept; TLC `COVERAGE` admits no outcome until OQ-004 (DM-14) |
| `module` | the path of a listed ModuleDeclaration | kept; must be listed |
| `config` | ConfigurationRef, required exactly for TLC | kept |
| `expect` | ExpectedOutcome class | corrected to [[D-028-the-expected-outcome-vocabulary-read-from-exit-code-and-report]] |
| `violates` | ExpectedOutcome.violates, present exactly when `Named` | corrected by D-028: required for assumption violations and an Apalache test's assertion, forbidden for deadlock and a TLC assertion |
| `kind` | ExpectedOutcome.kind, violations only | **value `PROPERTY` not justified**: it restates "the outcome is a holding one" ([[D-036-an-expected-outcome-is-a-holding-outcome-or-a-violation]]) |
| `claim` | Claim | kept, required |
| `constructs` | names of declared Constructs | kept; an undeclared name is a finding (INV-00026) |
| — | `notes` on a check | **added by the analysis** (D-032) |
| `simulate {traces, depth, seed}` | SimulateOptions, TLC `SIMULATE` only | **changed**: `seed` is required, with no default ([[D-038-a-check-carries-exactly-the-options-of-its-tool-and-mode]]) |
| `apalache {init, next, cinit, inv, length, max_run; before, action, assertion}` | ApalacheOptions | **model demands `temporal`**, the temporal properties an Apalache `PROPERTY_VIOLATED` check names (D-028, [[INV-00004-an-expected-violation-names-a-property-its-run-checks]]); **`deadlock` moves here** for Apalache; a seed for Apalache `SIMULATE` is demanded only if the pinned Apalache offers one (risk R8) |
| `dump_dot` | DumpDot, TLC `EXHAUSTIVE` only | kept |
| `deadlock` (check or ignore, with reason) | not allowed on TLC ([[D-033-a-tlc-checks-deadlock-setting-lives-in-its-configuration]]); for Apalache, `apalache.deadlock` | **changed** |
| — | `deadlock_reason`, for TLC and Apalache | **added** by D-033 |
| `workers` | ResourceLimits.workers, default 1 | **changed**: exactly 1 for a violation or a TLC simulation (D-038) |
| `timeout` | ResourceLimits.timeout, default 900 s | kept |
| `heap` | ResourceLimits.heap | kept; outranks the JVM variable ([[REQ-00016-set-jvm-options-per-run]]) |

Nothing in the draft is missing for the model beyond the rows marked
"added", "changed" or "demands"; the other fields apme's catalogue has and
the draft leaves out (`base`, `constants`, `invariants`, `properties`,
`covers`) stay out ([[D-017-a-check-names-a-configuration-file-on-disk]],
D-032).

### The illustrative manifest under the model

The draft's illustration (the `Counter` model) needs one addition: its
module is declared PlusCal, so it needs a `PLUSCAL` `TRANSLATION_CURRENT`
check ([[INV-00028-the-pluscal-flag-matches-the-module-and-is-checked]]).
Otherwise it stays valid: its holding checks carry no `kind`, its contrast
carries `kind: CONTRAST` and `violates`, and its `DERIVED` policy keeps no
file. It would become invalid
under the model in two cases it does not show: a holding check written with
`kind: PROPERTY`, and a TLC check with a `deadlock` field. An Apalache check
expecting a temporal property to be violated would carry
`temporal: "Termination"` beside `violates: "Termination"`.

## Evidence

- apme `master` `8f3a049`, `proto/apme/tlamodels/v1/catalogue.proto`
  (`Check` fields 1 to 20, `Apalache` fields 1 to 5: no temporal list).
- [[product-specification-model-directory]], tables "Model-level fields" and
  "Check fields".
