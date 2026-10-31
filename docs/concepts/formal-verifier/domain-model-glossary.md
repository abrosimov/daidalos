---
note_id: "20261031200000002"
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
  - "the domain analysis of formal-verifier, concepts/formal-verifier/domain-analysis-discovery-model.md (2026-10-31)"
fpf_patterns: []
---
# Domain model — ubiquitous language and predicate vocabulary

This facet of [[domain-model]] fixes the words of the model and the symbols
in which every invariant's `predicate` is written. A term not in this table
is not a term of the model. The Context column names where the term lives;
a term used in several contexts with one meaning says "all".

## Ubiquitous language

| Term | Definition | Context | Aliases |
|---|---|---|---|
| Model | aggregate: one TLA+ model as declared and as laid out on disk | Model Definition | model directory (its boundary on disk) |
| Model directory | the directory holding one manifest at its top; the Model aggregate's boundary on disk | Model Definition | — |
| Manifest | root of Model: the declared facts of one model, read strictly against one schema version | Model Definition | `manifest.txtpb` |
| ModelName | value: the model's name, as its main module is named | Model Definition | `model` |
| ModelStatus | value: `ACTIVE` or `HELD` | all | status |
| Held model | a model whose status is `HELD`: a candidate, not a contract | all | — |
| Qualification | value: one paragraph saying what the model is a candidate for and what it does not claim | Model Definition | — |
| Assumption | value: one load-bearing assumption, prose | Model Definition | — |
| NoteReference | value: a link to documentation for context — a `kadmos://` address, a repository-relative path or a URL — claiming nothing | Model Definition | notes |
| Anchor | value: a comment line `ariadne-kadmou[slug\|relation\|reference]` above a check or a property | Model Definition | code anchor |
| LibraryName | value: the registry name of a library a model uses | Model Definition, Toolchain Supply | — |
| SourceDependency | value: the path, relative to the manifest and inside the mount, of another model's module | Model Definition | — |
| CounterexamplePolicy | value: `KEPT_BYTE_FOR_BYTE`, `KEPT_CANONICAL`, `RECORD_AND_DIGEST` or `DERIVED` | Model Definition, Judging | policy |
| Keeping policy | a policy that keeps traces in the model directory; in the first product only `KEPT_BYTE_FOR_BYTE` | all | — |
| Construct | value: a named claim (name, claim) some holding check must establish | Model Definition | — |
| ModuleDeclaration | value: one listed module — path and PlusCal flag | Model Definition | module |
| Check | entity of Model: one declared run of one tool with one expected outcome | Model Definition, Judging | — |
| CheckId | value: unique, dotted, stable identity of a check within its manifest | all | id |
| Tool | value: `SANY`, `TLC`, `PLUSCAL`, `APALACHE`, `TLAPS` | all | verifier |
| Mode | value: what a tool is asked to do; the modes per tool are listed below | Model Definition, Judging | — |
| ConfigurationRef | value: path of the `.cfg` file a TLC check names | Model Definition | config |
| ConfigurationFacts | value: what a configuration declares — invariants, properties, `CHECK_DEADLOCK`, symmetry | Model Definition, Judging | — |
| ExpectedOutcome | value: either a holding outcome or a violation (class, violated property, kind) | Model Definition, Judging | expect |
| Holding outcome | expected class `HOLDS`, `PROVED`, `PARSES`, `TYPECHECKS` or `CURRENT` | all | — |
| Violation | expected class `INVARIANT_VIOLATED`, `PROPERTY_VIOLATED`, `DEADLOCK`, `ASSUMPTION_VIOLATED` or `ASSERTION_VIOLATED` | all | expected violation |
| Kind | value of a violation only: `CONTRAST`, `FINDING`, `WITNESS`, `PROBE` | all | — |
| Contrast | a violation of a rejected rival that must keep failing | all | rival |
| Finding | a violation showing a gap an open question names | all | — |
| Witness | a violation showing a case is reachable, so a holding check is not vacuous | all | — |
| Probe | a violation cross-checking an open question | all | — |
| Claim | value: one sentence saying what a check shows | Model Definition, Judging | — |
| DeadlockReason | value: why deadlock checking is off for a check | Model Definition | — |
| SimulateOptions | value: traces, depth and seed of a TLC simulation | Model Definition | simulate |
| ApalacheOptions | value: `init`, `next`, `cinit`, `inv`, `temporal`, `length`, `max_run`, `deadlock`; for `test` `before`, `action`, `assertion` | Model Definition | apalache |
| ResourceLimits | value: workers, timeout, heap of a check | Model Definition, Judging, Tool Execution | — |
| DirectoryListing | value: the files present in the model directory when it is validated | Model Definition | — |
| Finding (validation) | value: one broken rule — rule id, file, field or line, message | Model Definition | validation finding |
| ValidationReport | value: every finding of one validation, in one report | Model Definition | — |
| Template | the model directory this repository ships in the image, a Model that validates and passes | Model Definition | template model directory |
| JudgedRun | aggregate and root: one execution of the checks a selection names, in the image | Judging | judged run |
| Selection | value: the id patterns of a judged run and the checks they select | Judging | patterns |
| SourceSnapshot | value: the copy of the model's sources a judged run executes, under `.build/` | Judging | snapshot |
| CheckExecution | entity of JudgedRun: one selected check's execution | Judging | — |
| ObservedOutcome | value: what the tool reported — exit status, class, the set of named properties, message, counts | Judging | observed |
| Outcome reader | domain service and Judging's ACL: maps a tool's exit status and report to an ObservedOutcome | Judging | — |
| Verdict | value: `PASS`, `FAIL` or `INCONCLUSIVE`, with its reason | Judging | — |
| ObservedClass | value: an expected-outcome class, or `UNREAD` (exit status and report disagree, or the report is unknown), or `ERROR` (outside the vocabulary) | Judging | — |
| StateCounts | value: states generated, distinct states and depth, where the tool reports them | Judging | counts |
| KeptComparison | value: `NOT_APPLICABLE`, `MATCHED`, `DIFFERED`, `MISSING` or `REWRITTEN` | Judging | — |
| HoldingClass, ViolationClass | the class sets of a holding outcome and of a violation | Model Definition | — |
| DumpDot | value: whether a TLC exhaustive check writes its state graph under `.build/` | Model Definition | `dump_dot` |
| Purpose | value of an Invocation: `PASS_THROUGH` or `JUDGED` | Tool Execution | — |
| Deadline | value: the time after which a judged invocation's process group is stopped | Tool Execution | timeout |
| RunRecord | value: the protobuf JSON record a judged run writes; byte-stable | Judging | record |
| KeptCounterexample | aggregate and root: the committed package of one contrast or finding, `counterexamples/<check id>.json` | Judging | kept trace, package |
| CounterexamplePackage | value: run settings and trace of one violation, in apme's package form | Judging | package |
| Derived trace | a trace a run writes under `.build/` and nobody commits | Judging | — |
| Update request | the explicit flag of a judged run that rewrites kept counterexamples | Judging | — |
| Invocation | aggregate and root: one verifier process started by the entrypoint | Tool Execution | — |
| Pass-through run | an invocation the caller asked for by naming a verifier | Tool Execution | — |
| VerifierName | value: the first argument naming a verifier | Tool Execution | — |
| InjectedDefault | value: one documented default of a verifier, with the option it yields to | Tool Execution | default |
| RunEnvironment | value: uid and gid, `HOME`, `ISABELLE_HOME_USER`, `java.io.tmpdir`, scratch location | Tool Execution | — |
| Scratch directory | `.build/` of a model, or a temporary directory when the mount is read-only | all | `.build/` |
| ExitStatus | value: an exit code, or the signal that killed the process | Tool Execution, Judging | — |
| EntrypointExitCode | value: the entrypoint's own code — usage, invalid manifest, pin mismatch, judged run failed — in 64 to 74 | Tool Execution | — |
| PinSet | aggregate and root: the pins file of this repository | Toolchain Supply | pins |
| ToolPin | entity of PinSet: one external artefact — tool, version, build identity, locations, digests, banner, components | Toolchain Supply | pin |
| BuildIdentity | value: upstream build identifier and source commit | Toolchain Supply | — |
| PlatformDigest | value: platform, sha256, origin (upstream or built from source) | Toolchain Supply | — |
| Component | value: name and version of a part an artefact bundles (Z3, Isabelle, Zenon, LS4) | Toolchain Supply | back end |
| Banner | value: the version line a tool prints | Toolchain Supply, Judging | — |
| Mirror | this repository's release holding every verified artefact | Toolchain Supply | — |
| Registry | aggregate and root: the library registry file | Toolchain Supply | library registry |
| Library | entity of Registry: one library — name, source pin, modules | Toolchain Supply | — |
| ModuleServing | value: a module name and the tools that resolve it | Toolchain Supply | — |
| ImageRelease | aggregate and root: one version of the image | Toolchain Supply | release |
| PlatformImage | entity of ImageRelease: the image of one platform, with its digest and smoke result | Toolchain Supply | — |
| VersionTag | value: the immutable semantic version naming a release | Toolchain Supply | tag |
| Smoke suite | the template's judged run, the fixtures and one call of every verifier, on one platform | Toolchain Supply | — |
| Fixture | a captured tool report per tool and outcome, used to test the outcome reader | Judging, Toolchain Supply | — |
| Mira, Otto, Petra, Maintainer, Release pipeline | actors as [[domain-analysis-discovery-model]] defines them | all | — |

Commands and events are glossary terms too; each is defined where its
aggregate is: [[domain-model-model-definition]], [[domain-model-judging]],
[[domain-model-execution-and-supply]].

### Modes per tool, and the outcomes each admits

| Tool | Mode | Admissible expected classes |
|---|---|---|
| SANY | `PARSE` | `PARSES` |
| PLUSCAL | `TRANSLATION_CURRENT` | `CURRENT` |
| TLC | `EXHAUSTIVE`, `SIMULATE` | `HOLDS`, `INVARIANT_VIOLATED`, `PROPERTY_VIOLATED`, `DEADLOCK`, `ASSUMPTION_VIOLATED`, `ASSERTION_VIOLATED` |
| TLC | `COVERAGE` | none until [[OQ-004-how-a-judged-coverage-check-treats-actions-disabled-by-design]] is answered |
| APALACHE | `TYPECHECK` | `TYPECHECKS` |
| APALACHE | `CHECK`, `SIMULATE` | `HOLDS`, `INVARIANT_VIOLATED`, `PROPERTY_VIOLATED`, `DEADLOCK` |
| APALACHE | `TEST` | `HOLDS`, `ASSERTION_VIOLATED` |
| TLAPS | `PROVE` | `PROVED` |

## Predicate vocabulary

Predicates are first-order formulas over the sets and functions below, in
Unicode logic notation; `⊥` is "absent". The formal model writer may
transcribe them into TLA+ one to one.

**Model.** `M` is the set of manifests. For `m ∈ M`: `Checks(m)`,
`Modules(m)` (module declarations; `mod.path`, `mod.pluscal`),
`ListedPaths(m)` (module paths and configuration paths), `Constructs(m)`
(`k.name`), `ConstructNames(m)`, `Anchors(m)` (anchors in the manifest;
`a.slug`, `a.relation`, `a.reference`), `m.status`, `m.policy`
(a policy or `⊥`), `m.libraries`, `m.deps`, `Dir(m)` (paths present in the
directory), `Reserved = {counterexamples/, .build/}`, `Generated` (the
tools' generated patterns: `states/`, `*_TTrace_*`, `_apalache-out/`,
`.tlacache/`, `*.old`), `Findings(m)` (the validation report).

**Check.** For `c ∈ Checks(m)`: `c.id`, `c.tool`, `c.mode`, `c.module`,
`c.config`, `c.expect.class`, `c.expect.violates`, `c.expect.kind`,
`c.constructs`, `c.deadlockReason`, `c.workers`, `c.simulate`,
`c.apalache` (`.inv`, `.temporal`, `.deadlock`, `.assertion`), and
`Options(c)`, the set of option fields present. `cfg(c)` is the
ConfigurationFacts of `c.config` (`.invariants`, `.properties`,
`.checkDeadlock`, `.symmetry`, `.liveness` ⊆ `.properties`, the temporal
ones). `Assumptions(c)` are the named `ASSUME`s of `c.module` and the
modules it extends.

- `Holding ≜ {HOLDS, PROVED, PARSES, TYPECHECKS, CURRENT}`,
  `Violation ≜ {INVARIANT_VIOLATED, PROPERTY_VIOLATED, DEADLOCK, ASSUMPTION_VIOLATED, ASSERTION_VIOLATED}`.
- `Modes(t)`, `Outcomes(t, d)`, `Allowed(t, d)`, `Required(t, d)`: the
  modes of tool `t`, the classes of the table above, and the option fields
  allowed and required for tool `t` in mode `d`
  ([[D-038-a-check-carries-exactly-the-options-of-its-tool-and-mode]]).
- `Named(c) ≜ c.expect.class ∈ Violation \ {DEADLOCK} ∧ ¬(c.tool = TLC ∧ c.expect.class = ASSERTION_VIOLATED)`.
- `Checked(c)`: for TLC, `cfg(c).invariants ∪ cfg(c).properties ∪ Assumptions(c)`;
  for Apalache `CHECK` and `SIMULATE`, `c.apalache.inv ∪ c.apalache.temporal`;
  for Apalache `TEST`, `{c.apalache.assertion}`; otherwise `{}`.
- `SameClass(c) ≜ {p ∈ Checked(c) : classOf(c.tool, p) = c.expect.class}`.
- `ReportsName(t, k)`: the pinned build of tool `t` names the violated
  property of class `k` in its report (TLC 1.8.0 line: invariants, action
  and temporal properties, assumptions; Apalache: none).
- `KeepsTrace(m, c) ≜ m.policy = KEPT_BYTE_FOR_BYTE ∧ c.expect.kind ∈ {CONTRAST, FINDING}`.

**Judging.** `R` is the set of judged runs; for `r ∈ R`: `r.model`,
`r.patterns`, `r.update`, `r.image`, `r.platform`, `Selected(r) ⊆ Checks(r.model)`,
`Exec(r)` (one execution per selected check), `record(r)`, `r.succeeded`.
For an execution `e`: `e.check`, `e.exit`, `e.report`, `e.timedOut`,
`e.observed.class`, `e.observed.named` (a set of property names),
`e.verdict ∈ {PASS, FAIL, INCONCLUSIVE}`, `Package(e)`.
`Read(t, x, s)` is the outcome reader for tool `t`, exit status `x`,
report `s`; `Disagree(t, x, s)` holds when exit status and report give
different classes.
`Matches(e) ≜ e.observed.class = e.check.expect.class ∧ (Named(e.check) ⇒ e.observed.named = {e.check.expect.violates})`.
`Kept(m, id)` is the file `counterexamples/<id>.json` or `⊥`;
`Writes(f)` the writes of file `f`, each with `w.run` and `w.check`.

**Tool Execution.** `P` is the set of pass-through runs; for `p ∈ P`:
`p.verifier`, `p.callerArgs`, `p.effectiveArgs`, `p.toolExit`,
`p.killedBy` (a signal or `⊥`), `p.containerExit`, `p.containerUid`,
`p.workdir`. `Defaults(v)` is the default table of verifier `v`
([[D-029-pass-through-adds-a-fixed-documented-set-of-defaults]]) and
`Reported(v)` the defaults the tools report lists; `opt(d)` is the option a
default sets; `OptionsOf(args)` the options in an argument list. For any run
`x` (judged, manifest-driven or pass-through): `Mount`, `Written(x)` and
`Created(x)` (paths in the mount), `owner(f)`, `NetworkUse(x)`,
`ConfigReads(x)`, `Image`.
`ToolCodes ≜ {0, 2, 3, 4, 10..14, 75..77, 120, 150..153, 255}`,
`JvmCodes ≜ {1}`, `RuntimeCodes ≜ {125, 126, 127} ∪ {128 + n : n ∈ 1..64}`,
`EntrypointCodes` the entrypoint's own codes.

**Toolchain Supply.** `I` is the set of published image releases; for
`img ∈ I`: `img.tag`, `img.platforms`, `Pins(img)`, `External(img, p)` (the
files of platform `p` not built from this repository's source),
`sha256(f)`, `pin.digest[p]`, `version(img, p, x)` and
`sourceRevision(img, p, x)` for a tool, library or back end `x`,
`DigestHistory(t)` the digests tag `t` has named since publication.
`Lib(l, t)` the module names library `l` serves to tool `t`,
`Standard` the standard modules, `RegistryNames` every module name in the
registry. `Candidates(n, m, t)` are the files named `n` among
`ListedPaths(m)`, `m.deps`, `Standard` and `⋃ {Lib(l, t) : l ∈ m.libraries}`;
`Refs(c)` the module names the closure of `c.module` extends or instantiates.

**Further symbols.**

- Runs. `ManifestRuns` are the runs of ValidateDirectory and ListChecks
  (CopyTemplate writes only into its target, DM-13 of [[domain-model]]);
  `Runs ≜ R ∪ P ∪ ManifestRuns`; `P` holds only pass-through runs that
  started a tool. Every run `x` has `x.model` (where it has one),
  `x.workdir` and `x.containerUid`. `Under(d)` is the set of paths below
  directory `d` of the model directory; `ext(f)` a path's extension;
  `moduleName(f)` the module a file declares; `content(m)` every byte of
  the model directory outside `.build/`; `bytes(x)` a file's or record's
  serialised bytes; `x ⊕ [f ↦ v]` is `x` with field `f` set to `v`.
- Configuration and modules. `cfg(c).checkDeadlock` is `TRUE` when the
  configuration does not set `CHECK_DEADLOCK`. `module(c)` is the
  ModuleDeclaration whose path is `c.module`; `HasAlgorithm(mod)` holds when
  the module's text has a PlusCal algorithm (`--algorithm` or
  `--fair algorithm` in a comment); `text(path)` is a module's committed text
  in the run's snapshot; `Translate` the pinned translator; `Normalise` the
  one fixed normalisation of [[REQ-00037-translate-pluscal-without-touching-other-files-and-detect-stale-translations]].
- Anchors. `AnchorsIn(Mount)` are the anchors in every manifest and module of
  the mount; `SlugForm` and `RefForm` the slug and reference syntax of
  kadmos's `standards/code-anchors.md`.
- Policies and kept files. `Implemented ≜ {KEPT_BYTE_FOR_BYTE, DERIVED}` in
  the first product; `KeptIds(m)` the ids of the files under
  `counterexamples/`. A write `w ∈ Writes(f)` has `w.run` (a judged run) and
  `w.exec` (the execution it wrote from).
- Status. `Outputs(m)` are the listing entries, verdicts and records about
  model `m`, each with `o.status`. `Select(m, ps)` is the set of checks
  patterns `ps` select, `Inv(m, c)` the arguments and environment of the
  invocation of check `c`, and `Judge(m, c, o)` the verdict for observation
  `o`.
- Constructs. `Unestablished(m) ≜ {k ∈ Constructs(m) : ¬∃ c ∈ Checks(m) : k.name ∈ c.constructs ∧ c.expect.class = HOLDS}`;
  `f.subject` is what a validation finding is about.
- Proofs. `e.tlapm` is what tlapm reported under `--strict`: `.completed`,
  `.failed`, `.missing`, `.omitted`, `.selected` (counts of obligations and
  steps).
- Configuration sources. `UserConfig` are user-level tool configuration
  files wherever `HOME` points (`.tlaplus/apalache.json`);
  `Stray(d) ≜ {d/.apalache.json}`.
- Images. `Components(img)` are every tool, library and proof back end of a
  release; `pin.files` the files a pin covers.
