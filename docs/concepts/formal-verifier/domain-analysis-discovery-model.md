---
note_id: "20261031180000004"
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
  - "the product specification of formal-verifier, concepts/formal-verifier/ (2026-10-31)"
  - "abrosimov/apme master 8f3a049, proto/apme/tlamodels/v1/"
  - "abrosimov/nomos 51455e1, proto/nomos/tla/v1/model_manifest.proto"
fpf_patterns: []
---
# Domain analysis — discovery model

This facet of [[domain-analysis]] is the lightweight model the domain
modeller formalises next: the entities of the first product, how they
relate, the rules that must always hold (each an invariant note), the
boundaries, and the events, commands and actors. It is a discovery model,
not a design: names are domain words, not types or fields.

## Entities

| Entity | What it is | Key attributes | Constraints |
|---|---|---|---|
| Model directory | one TLA+ model as checked, anywhere in a repository | path, manifest, status | exactly one manifest at its top |
| Manifest | the declared facts of one model | schema version, model name, status, qualification, policy for counterexamples | read strictly against one schema version |
| Module | a `.tla` file the manifest lists | path, role, PlusCal or not | its name resolves to one file only |
| Configuration | a `.cfg` file a TLC check names | path; constants, invariants, properties, deadlock setting | the single source of what TLC checks |
| Check | one declared run with one declared outcome | id, tool, mode, module, configuration, expected outcome, violated property, kind, claim, timeout | id unique and stable |
| Expected outcome | what a check must report | class, property, kind | one per check; no default |
| Observed outcome | what the tool reported | exit status, class, named properties, counts | read from the tool's own report |
| Verdict | the judgement of one check | pass, fail, inconclusive | pass only on an exact match |
| Judged run | one execution of selected checks in the image | patterns, image version, platform | passes only when every check passes |
| Run record | the machine-readable result of a judged run | per check: expected, observed, verdict; tool banners; image version | byte-stable for the same inputs |
| Kept counterexample | a committed trace of a contrast or finding | check id, run record, trace | written only by the tool on request |
| Derived trace | a trace produced by a run and not committed | check id, format | under scratch only |
| Counterexample policy | how a model treats traces of expected violations | kept byte for byte, kept canonical, record and digest, derived | declared; no default |
| Construct | a named claim some holding check must establish | name, claim | (with REQ-00035) at least one holding check |
| Library | a registry entry beyond the model's own modules | name, version, modules, tools it serves | a model declares the libraries it uses |
| Tool pin | one external artefact the image contains | tool, version, build identity and commit, upstream URL, mirror URL, sha256 per platform, banner | the image's bytes match it |
| Image | one published version of the toolkit | version tag, digest, platforms, pins | a tag names one digest |
| Verifier | a bundled tool the image can start | name, modes, exit-code scheme | — |
| Pass-through run | one verifier started with the caller's arguments | verifier, arguments, injected defaults | outcome is the tool's own |
| Scratch directory | `.build/` of a model | per-run subdirectories | never committed |
| Anchor | a comment line tying a property or check to a note | slug, relation, reference | slug unique in its repository |
| Note reference | a link from a manifest or check to documentation | kadmos address, or path or URL | context only, claims nothing |

## Relationships

- A model directory has one manifest; the manifest lists 1..n modules and
  1..n checks, and 0..n constructs, libraries and source dependencies.
- A check targets one module, uses at most one configuration (TLC) or one set
  of Apalache operators, and has one expected outcome.
- A judged run executes 1..n checks; each execution yields one observed
  outcome and one verdict; the run yields one run record.
- A check of kind contrast or finding has 0..1 kept counterexample, according
  to the model's policy.
- A check establishes 0..n constructs; an anchor names one check or one
  property and one note.
- An image contains one pin per external artefact per platform and serves
  every verifier.
- A source dependency is a module of another model directory inside the same
  mount.

## Invariants

Each is a note with its statement, why it must hold and how a violation
shows; the domain modeller adds the predicates.

**Judging**

- [[INV-00001-a-check-passes-only-on-its-declared-outcome-and-property]]
- [[INV-00002-a-judged-run-passes-only-when-every-selected-check-passes]]
- [[INV-00003-every-check-declares-exactly-one-expected-outcome]]
- [[INV-00004-an-expected-violation-names-a-property-its-run-checks]]
- [[INV-00005-an-expected-violation-is-identifiable-from-the-tools-report]]
- [[INV-00006-a-violated-property-is-named-only-from-the-tools-report]]
- [[INV-00022-a-proof-is-proved-only-with-no-failed-or-omitted-obligation]]
- [[INV-00025-deadlock-checking-is-off-only-with-a-stated-reason]]

**The model directory**

- [[INV-00017-the-manifest-and-the-directory-name-the-same-files]]
- [[INV-00019-a-committed-pluscal-translation-regenerates-unchanged]]
- [[INV-00021-every-module-reference-resolves-to-exactly-one-source]]
- [[INV-00023-every-declared-construct-is-established-by-a-holding-check]]
- [[INV-00024-check-ids-are-unique-and-stable]]

**Evidence and status**

- [[INV-00013-a-kept-counterexample-is-written-only-on-explicit-request]]
- [[INV-00014-a-model-with-an-expected-violation-declares-its-counterexample-policy]]
- [[INV-00015-a-held-model-carries-no-evidences-anchor-and-reports-as-held]]
- [[INV-00016-held-checks-run-and-are-judged-as-active-ones]]
- [[INV-00018-two-judged-runs-give-byte-identical-records]]

**The image and the run environment**

- [[INV-00007-entrypoint-exit-codes-are-disjoint-from-tool-and-docker-codes]]
- [[INV-00008-every-external-artefact-matches-its-pinned-sha256]]
- [[INV-00009-a-version-tag-names-one-image-digest]]
- [[INV-00010-both-platforms-carry-the-same-tool-and-back-end-versions]]
- [[INV-00011-a-judged-run-writes-only-under-the-scratch-directory]]
- [[INV-00012-files-a-run-creates-belong-to-the-directorys-owner]]
- [[INV-00020-no-run-reads-outside-the-mount-and-the-image]]

## State transitions

**Check, within one judged run:** declared → running → observed →
judged {pass | fail | inconclusive}. `inconclusive` is reached only by the
check's timeout. No transition leads from `fail` or `inconclusive` to
`pass` within the run.

**Kept counterexample (policy kept byte for byte):** absent → written (on
the explicit request, from a run whose verdict is pass) → matching | differing
on each later run; differing → rewritten only on the explicit request.

**Tool pin:** proposed → verified at build on each platform → mirrored →
published in an image; a changed upstream asset never changes a published
pin, it only makes the mirror the only source.

**Model status:** held ⇄ active, by a change of the manifest; nothing in a
run changes it.

## Boundaries

- **In scope (first product):** pass-through of every bundled verifier;
  validation, listing, judged runs, run records and the counterexample
  policies the first product implements; the template; the rules; building,
  verifying, mirroring and publishing the image.
- **Out of scope:** the CLI on a host, packages, `doctor`, CI tiers,
  performance work, migration of apme and nomos, canonical trace forms,
  constant inheritance, trace validation of implementations.
- **Outside the model by design:** the content of the notes a model links
  to (the vault's validator owns their resolution), the correctness of the
  bundled tools themselves, and the hardware a run executes on.

## Event and command discovery

### Domain events

| Event | Description | Trigger |
|---|---|---|
| VerifierStarted | a pass-through or judged run started a tool with its arguments and injected defaults | entrypoint |
| VerifierExited | the tool ended with an exit status or a signal | the tool |
| DirectoryValidated | validation finished, with zero or more findings, each with rule id and location | ValidateDirectory |
| CheckObserved | the observed class, named properties and counts of one check were read | VerifierExited in a judged run |
| CheckJudged | one check received pass, fail or inconclusive | CheckObserved, or the check's timeout |
| CheckTimedOut | a check exceeded its timeout and its process group was stopped | timer |
| RunRecordWritten | the record of a judged run was written | end of a judged run |
| KeptCounterexampleMatched / KeptCounterexampleDiffered | the run's trace equalled, or did not equal, the kept one | judged run under a keeping policy |
| KeptCounterexampleRewritten | a kept trace was written from the run | UpdateKeptCounterexamples |
| TemplateCopied | the template's files appeared in the caller's directory | CopyTemplate |
| UpstreamAssetReplaced | upstream replaced an asset under a fixed name | upstream release process |
| ArtefactVerified / ArtefactRejected | an artefact matched, or did not match, its pin | image build |
| ArtefactMirrored | a verified artefact was attached to this repository's release | image build |
| PlatformImageBuilt | one platform's image was built | release pipeline |
| SmokeSuitePassed / SmokeSuiteFailed | the template and the fixtures were judged on one platform | release pipeline |
| ImagePublished | a multi-platform image was pushed under a new version tag | release pipeline |
| PinChanged | a tool pin was replaced by a reviewed change | maintainer |

### Commands

| Command | Actor | Triggers event |
|---|---|---|
| RunVerifier | Mira, Otto, Petra | VerifierStarted, VerifierExited |
| ValidateDirectory | Mira, Otto, Petra | DirectoryValidated |
| ListChecks | Otto, Mira | — (a query) |
| RunChecks | Mira, Otto, Petra | CheckObserved, CheckJudged, RunRecordWritten |
| UpdateKeptCounterexamples | Mira | KeptCounterexampleRewritten |
| ReportTools | Otto | — (a query) |
| CopyTemplate | Petra | TemplateCopied |
| ChangePin | Maintainer | PinChanged |
| BuildImage | Release pipeline | ArtefactVerified or ArtefactRejected, ArtefactMirrored, PlatformImageBuilt |
| RunSmokeSuite | Release pipeline | SmokeSuitePassed or SmokeSuiteFailed |
| PublishImage | Release pipeline | ImagePublished |

### Actors

| Actor | Type | Description |
|---|---|---|
| Mira | Human | the model author; in practice the owner |
| Otto | System (agent) | the modelling agent in a sandbox with Docker and no JDK |
| Petra | Human | an outside adopter with her own specification |
| Maintainer | Human | whoever changes pins and releases; today the owner |
| Release pipeline | System | builds, verifies, mirrors, smoke-tests and publishes |
| Upstream projects | External system | tlaplus/tlaplus, apalache-mc/apalache, tlaplus/tlapm, tlaplus/CommunityModules, Z3, Isabelle |
| Container runtime | External system | Docker or a compatible engine on the caller's host |
| Registry | External system | GitHub's container registry |

## Evidence

- The entities and their attributes follow the specification's facets
  ([[product-specification-model-directory]],
  [[product-specification-image]]) and apme's schemas (`8f3a049`,
  `proto/apme/tlamodels/v1/catalogue.proto`, `results.proto`,
  `counterexample.proto`, `pins.proto`).
- The tool pin's build identity and commit come from the release API
  findings in [[domain-analysis-verifier-behaviour]] and
  [[D-030-a-rolling-upstream-build-is-pinned-by-its-build-tag-and-commit]].
