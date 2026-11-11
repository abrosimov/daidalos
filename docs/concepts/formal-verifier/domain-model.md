---
note_id: "20261031200000001"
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
  - "the domain analysis of formal-verifier, concepts/formal-verifier/domain-analysis*.md (2026-10-31)"
  - "the product specification of formal-verifier, concepts/formal-verifier/ (2026-10-31)"
  - "abrosimov/apme master 8f3a049, proto/apme/tlamodels/v1/, internal/tlamodels/check/run.go, internal/tlamodels/counterexample/counterexample.go"
  - "abrosimov/nomos 51455e1, proto/nomos/tla/v1/model_manifest.proto"
fpf_patterns: []
---
# Domain model — formal-verifier, first product

This note formalises [[domain-analysis-discovery-model]] into bounded
contexts, aggregates, commands, events, state machines and invariant
predicates, for the first product (**Agreed**,
[[D-013-the-first-product-is-the-image-the-template-and-the-rules]]): the
image, the template model directory and the rules. The implementation
planner, the engineers who write the manifest schema and the entrypoint, and
the formal model writer read it. Everything here is **Proposal** unless it
names an accepted decision; the structural ruling is
[[D-035-the-first-products-domain-is-four-bounded-contexts]].

Facets of this model:

- [[domain-model-glossary]] — the ubiquitous language and the predicate
  vocabulary every invariant's `predicate` is written in.
- [[domain-model-model-definition]] — the Model aggregate: the manifest, its
  checks, expected outcomes, policies; validation and the template.
- [[domain-model-judging]] — the JudgedRun and KeptCounterexample
  aggregates and the outcome reader.
- [[domain-model-execution-and-supply]] — the VerifierInvocation aggregate
  (pass-through and the process a judged check runs in) and the PinSet,
  LibraryRegistry and ImageRelease aggregates.
- [[domain-model-bridge]] — what the manifest schema, the entrypoint and the
  directory layout are in terms of this model, and the field-by-field
  differences from the drafted manifest.

## Shape of the domain

The domain is **complicated, not large**: one deployable binary, one build
pipeline, files on disk and no database. It still has four languages that
mean different things by the same words — "run", "outcome", "check" — so it
is modelled as four bounded contexts, three of which are packages of one
binary ([[D-035-the-first-products-domain-is-four-bounded-contexts]]).

| Context | Subdomain | Domain vision | Aggregates (root) |
|---|---|---|---|
| Model Definition | Core | A model directory states, in one strict manifest, every check and the exact outcome it must report, and is refused before anything runs when it breaks a rule. | Model (Manifest) |
| Judging | Core | A judged run turns each selected check into pass, fail or inconclusive by comparing what the tool reported with what the check declared, and never reads a near match as a pass. | JudgedRun (JudgedRun); KeptCounterexample (KeptCounterexample) |
| Tool Execution | Supporting | Any bundled verifier starts in the container with the caller's arguments plus a documented set of defaults, as the directory's owner, writing only to scratch, and its exit status reaches the caller unchanged. | VerifierInvocation (Invocation) |
| Toolchain Supply | Supporting | Every external artefact in a published image is the pinned one, on both platforms, and a version tag names one image for ever. | PinSet (PinSet); LibraryRegistry (Registry); ImageRelease (ImageRelease) |

Later horizons appear only as external contexts on the map: the host CLI with
its packages and `doctor`, the CI tiers, performance work, and the migration
of apme and nomos ([[D-013-the-first-product-is-the-image-the-template-and-the-rules]]).

## Context map

```mermaid
graph LR
  subgraph product["First product"]
    MD["Model Definition<br/>(core)"]
    JU["Judging<br/>(core)"]
    TE["Tool Execution<br/>(supporting)"]
    TS["Toolchain Supply<br/>(supporting)"]
  end
  UP["Upstream verifier projects<br/>(external)"]
  CR["Container runtime<br/>(external)"]
  GH["Image registry GHCR<br/>(external)"]
  DV["Documentation vault<br/>kadmos + Lynkeus (external)"]
  CLI["Host CLI, packages, doctor<br/>(later)"]
  CI["CI tiers<br/>(later)"]
  MIG["Migration of apme, nomos<br/>(later)"]
  PERF["Performance work<br/>(later)"]

  MD -- "PL: manifest schema" --> JU
  TE -- "OHS: invocation and report stream" --> JU
  TS -- "PL: pins, registry" --> TE
  TS -- "PL: registry" --> MD
  UP -- "ACL: outcome reader" --> JU
  UP -- "conformist: launchers as shipped" --> TE
  UP -- "ACL: build identity, mirror" --> TS
  CR -- "conformist: PID 1, uid, signals" --> TE
  TS -- "conformist: publish" --> GH
  DV -- "PL: code-anchor syntax" --> MD
  MD -- "PL: manifest schema" --> CLI
  TS -- "PL: pins" --> CLI
  JU -- "PL: run record" --> CI
  MD -- "PL: tool and mode" --> CI
  MD -- "conformist" --> MIG
  JU -- "constraint: several inv per check" --> PERF
```

Arrows run from upstream to downstream. Every relation, read from both sides:

| Upstream | Downstream | Upstream's role | Downstream's role | Carried by |
|---|---|---|---|---|
| Model Definition | Judging | supplier of the Published Language `manifest.txtpb` | customer; reads the Model aggregate, never writes it | in-process call on the parsed, validated manifest |
| Tool Execution | Judging | Open Host Service: start an invocation with a deadline, return exit status and report | customer; owns the reading of the report | in-process call |
| Upstream verifier projects | Judging | upstream with its own report formats (four exit-code schemes) | Anti-Corruption Layer: the outcome reader maps exit status and report to an observed outcome ([[D-028-the-expected-outcome-vocabulary-read-from-exit-code-and-report]]) | captured report text |
| Upstream verifier projects | Tool Execution | upstream shipping launchers (`apalache-mc`, Isabelle) | conformist: runs them as shipped ([[D-027-the-entrypoint-stays-the-parent-of-the-tool-it-starts]]) | process start |
| Upstream verifier projects | Toolchain Supply | upstream re-publishing assets under moving tags | Anti-Corruption Layer: a pin names build and commit, the mirror is the source of record ([[D-030-a-rolling-upstream-build-is-pinned-by-its-build-tag-and-commit]]) | release API, downloads |
| Toolchain Supply | Tool Execution | supplier of the Published Language `pins.txtpb` and the registry | conformist; verifies an artefact against its pin before starting it | files baked into the image |
| Toolchain Supply | Model Definition | supplier of the registry (which module serves which tool) | conformist; validation resolves modules against it ([[D-034-the-registry-states-which-tools-each-library-serves]]) | file baked into the image |
| Container runtime | Tool Execution | upstream with fixed process and file semantics | conformist; the entrypoint is PID 1 and switches uid ([[D-027-the-entrypoint-stays-the-parent-of-the-tool-it-starts]]) | `docker run` |
| Image registry (GHCR) | Toolchain Supply | upstream service | conformist publisher ([[D-026-the-image-is-published-to-ghcr-with-immutable-version-tags]]) | push of a multi-platform manifest |
| Documentation vault | Model Definition | supplier of the code-anchor syntax (kadmos `standards/code-anchors.md`) | conformist for syntax only; resolution stays with Lynkeus ([[D-032-model-links-follow-the-repositorys-documentation-form]]) | comment lines |
| Model Definition, Toolchain Supply | Host CLI (later) | suppliers of manifest and pins schemas | conformist through the same generated types ([[D-010-goreleaser-packages-fetch-pinned-tools-and-doctor-checks-the-host]]) | files |
| Judging, Model Definition | CI tiers (later) | suppliers of the run record and of each check's tool and mode | customer; selects the cheap tier from tool and mode ([[D-007-ci-runs-a-cheap-tier-per-pull-request-and-a-full-tier-weekly]]) | files |
| Model Definition | Migration (later) | supplier of the standard | conformist: every apme check and nomos variant must be expressible ([[domain-analysis-model-walkthrough]]) | manifests |
| Judging | Performance work (later) | supplier of the judging rules | customer that may change how checks are scheduled, not how they are judged | — |

## Constraints carried forward

From [[domain-analysis]], mapped to the contexts they bind.

| Constraint | Type | Impact | Affected contexts | Mitigation |
|---|---|---|---|---|
| Reading outcomes faithfully (primary) | Technical | five tools, four exit-code schemes; an error turns a deviation into a pass | Judging | outcome reader as ACL; [[INV-00001-a-check-passes-only-on-its-declared-outcome-and-property]], [[INV-00006-a-violated-property-is-named-only-from-the-tools-report]]; fixture suite per tool and outcome |
| tlapm with arm64 back ends | Technical | riskiest build of the cycle | Toolchain Supply | [[D-031-tlaps-for-arm64-uses-the-upstream-back-end-versions-built-from-source]]; fallback [[OQ-003-what-the-arm64-image-ships-if-tlaps-cannot-be-built-for-it]] |
| Upstream assets replaced in place | External | a pinned rebuild fails after the next upstream push | Toolchain Supply | mirror as source of record (D-030) |
| Container process and file semantics | Technical | PID 1 signals, orphans, root-owned files, no home for Isabelle | Tool Execution | D-027, [[REQ-00033-keep-implicit-tool-output-in-scratch-and-write-as-the-directory-owner]] |
| Tool output beyond the caller's arguments | Technical | litter in the model directory, overwritten `.cfg` | Tool Execution | [[D-029-pass-through-adds-a-fixed-documented-set-of-defaults]], [[INV-00031-pass-through-adds-exactly-the-documented-defaults-the-caller-did-not-give]] |
| Apalache on PlusCal translations | Technical | the template's Apalache checks may need an entry module (not verified) | Model Definition (template) | risk R5 |
| Base image glibc | Technical | a Z3 5.x arm64 binary needs glibc 2.38 | Toolchain Supply | removed by D-031 |
| Two-minute budget on two CPUs | Organisational | Petra's first impression | Toolchain Supply (smoke suite), Model Definition (template) | [[REQ-00034-the-template-checks-in-two-minutes-on-two-cpus]] |

## Risks carried forward

| Risk | Likelihood | Impact | Affected contexts | Mitigation |
|---|---|---|---|---|
| R1 — Z3 4.8.9 does not build on aarch64 | medium | TLAPS parity lost on arm64 | Toolchain Supply | time box; OQ-003 |
| R2 — a TLC master build changes a message the judge parses | high over a year | judged outcomes flip silently | Judging | fixture suite on every pin change ([[INV-00006-a-violated-property-is-named-only-from-the-tools-report]]) |
| R3 — Isabelle fails under an arbitrary uid | high without a writable home | every Isabelle proof fails on Linux CI | Tool Execution | RunEnvironment gives `HOME` and `ISABELLE_HOME_USER` under scratch |
| R4 — `--strict` absent from the pinned tlapm | low | proofs read success on failure | Toolchain Supply, Judging | the build refuses the pin (D-030) |
| R5 — Apalache cannot typecheck the template's translation | medium | template needs an entry module | Model Definition | template design |
| R6 — two-minute budget missed | medium | REQ-00034 fails | Toolchain Supply | measure in week one |
| R7 (new) — TLC with several workers reports state counts that vary between runs | medium (inference, not run) | [[INV-00018-two-judged-runs-give-byte-identical-records]] fails for a holding check with `workers > 1` | Judging | fixture: run one multi-worker holding check twice; if counts differ, the record omits `states_generated` for such checks |
| R8 (new) — the pinned Apalache `simulate` takes no seed | unknown (not verified) | an Apalache simulation's record is not reproducible | Judging, Model Definition | check the pinned Apalache's options at build; until then an Apalache simulate check is not in the template |

## Decisions made

Every modelling decision the evidence did not state outright. Decisions that
change the standard are notes; the rest are rows here.

| # | Decision | Reason | Basis |
|---|---|---|---|
| DM-1 | Four bounded contexts, three in one binary | see [[D-035-the-first-products-domain-is-four-bounded-contexts]] | analysis, modeller judgement |
| DM-2 | The Model aggregate's root is the Manifest; the directory listing is a value object read at validation | the product never writes the manifest; one identity (the directory path) | [[INV-00011-a-judged-run-writes-only-under-the-scratch-directory]] |
| DM-3 | KeptCounterexample is its own aggregate, keyed by check id, not part of JudgedRun | it is committed and outlives every run; its write rule is its own invariant | [[INV-00013-a-kept-counterexample-is-written-only-on-explicit-request]], apme `counterexample.go` |
| DM-4 | Holding outcomes and violations are two variants of one value object; `kind` only on violations | see [[D-036-an-expected-outcome-is-a-holding-outcome-or-a-violation]] | D-028 |
| DM-5 | A module declares no role | see [[D-037-a-module-declaration-carries-a-path-and-the-pluscal-flag-only]] | no rule reads it |
| DM-6 | Options fit tool and mode; Apalache `temporal`; one worker for violations and simulations; required seed; one translation check per PlusCal module | see [[D-038-a-check-carries-exactly-the-options-of-its-tool-and-mode]] | D-028, INV-00004, INV-00018 |
| DM-7 | Missing kept counterexample fails; files under `counterexamples/` nobody keeps are findings | see [[D-039-a-missing-or-unowned-kept-counterexample-is-a-failure]] | apme `counterexample.go:147-154` |
| DM-8 | A judged run requires a model with no validation finding and runs on a source snapshot | see [[D-040-a-judged-run-starts-only-on-a-valid-model-and-runs-on-a-snapshot]] | INV-00003, apme `run.go` |
| DM-9 | A note reference's form is read from its syntax; the image does not decide whether the repository has a vault | the mount may not contain the repository root; D-032 gives the image syntax and slug uniqueness only | D-032 |
| DM-10 | INV-00023's establishing outcome stays `HOLDS`; a `PROVED` check does not establish a construct | the invariant, REQ-00035 and apme's `verify` all say "holds"; widening it is a successor's job | INV-00023, REQ-00035 |
| DM-11 | INV-00014 still asks for a policy when the only violations are witnesses or probes, although the policy acts only on contrasts and findings | the invariant says so, and the cost is one line | INV-00014, analysis "Counterexamples" item 2 |
| DM-12 | Domain events are facts written to the run record, standard error or release notes, not messages | one process, no subscribers; an event bus would be machinery without a consumer | prime directive |
| DM-13 | `CopyTemplate` refuses a target that already holds any file the template would write | an overwrite of Petra's files cannot be undone | REQ-00023 row 1 |
| DM-14 | Coverage is a mode with no admissible expected outcome until OQ-004 is answered | D-028 gives coverage no value | D-028, OQ-004 |

## Verification

- [x] V1 — Aggregate roots exist: seven aggregates, each with one root
  (Manifest, JudgedRun, KeptCounterexample, Invocation, PinSet, Registry,
  ImageRelease); every entity is reached only through its root.
- [x] V2 — Value objects immutable: every value object is replaced, never
  changed; the only mutable state is in roots and the entities Check,
  CheckExecution, ToolPin, Library and PlatformImage.
- [x] V3 — Events past tense: all events in the facets are past participles
  (`DirectoryValidated`, `CheckJudged`, `ImagePublished` …).
- [x] V4 — Commands have preconditions: every command in the facets lists
  them. Exception documented: the queries `ListChecks` and `ReportTools`
  have only "the manifest parses" and "the image starts" as preconditions.
- [x] V5 — Invariants have predicates: INV-00001 to INV-00031 carry a
  `predicate` in the vocabulary of [[domain-model-glossary]] and are
  `status: formal`.
- [x] V6 — Context map symmetric: every arrow of the diagram has a row naming
  the role on both sides.
- [x] V7 — Glossary complete: every aggregate, entity, value object, command
  and event name of the facets has a glossary entry.
- [x] V8 — State machines complete: every state is reachable from an initial
  state and either terminal or has an outgoing transition; checked per
  diagram in the facets.

### Competing boundaries, weighed

No advocate briefs were run. The candidates considered for the context
boundary, judged on simplicity, fit with the analysis' language and
reversibility:

| ID | Candidate | Verdict |
|---|---|---|
| OPT-1 — one context (baseline) | manifest, judging, pass-through and pins in one model | dropped: "run" and "outcome" mean a tool's exit status in pass-through and a class with property names in judging; pins have a build-time lifecycle no run shares |
| OPT-2 — two contexts | standard (manifest, rules) and runtime (everything else) | dropped: puts the build pipeline's pins and releases into the run-time binary's model |
| OPT-3 — four contexts, three in one binary | as above | **chosen**: each language has one home, and only Toolchain Supply leaves the binary |
| OPT-4 — five contexts | OPT-3 with the outcome reader as its own context | dropped: the reader has no language of its own; it is Judging's ACL |
| OPT-5 — combination of OPT-3 and OPT-1 | OPT-3's contexts as packages of one module, with no events between them | taken into OPT-3 as its bridge (DM-12) |

What would change the pick: a second deployable that runs checks without the
entrypoint (the host CLI), which would make Tool Execution's open host
service a real interface; it still fits OPT-3.

## Blockers for the user

None. The model assumes the owner's pending answers as follows, and nothing
in it waits on them: [[OQ-004-how-a-judged-coverage-check-treats-actions-disabled-by-design]]
(coverage has no outcome yet, DM-14); acceptance of D-027 to D-034 and D-035 to
D-040; the counterexample policies of D-021.

## Evidence

- apme `master` `8f3a049`: `internal/tlamodels/check/run.go:72-93` (a
  package is compared only after the outcome matches; a difference turns
  pass into fail; runs use a snapshot of the sources) and
  `internal/tlamodels/counterexample/counterexample.go:131-154` (a missing
  package reads "is not kept" and fails the check).
- apme `8f3a049`: `proto/apme/tlamodels/v1/catalogue.proto`,
  `results.proto`, `counterexample.proto`, `pins.proto` (fields compared in
  [[domain-model-bridge]]).
- Everything else is the evidence of [[domain-analysis]] and its facets; no
  tool was run in this session.
