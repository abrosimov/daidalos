---
note_id: "20261031180000001"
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
  - "tla-toolkit-plan-prompt.md (owner's plan prompt, iCloud Drive, read 2026-10-31)"
  - "abrosimov/apme master 8f3a049, snapshot /tmp/claude-501/sources/apme/"
  - "abrosimov/nomos 51455e1, working copy"
  - "abrosimov/kadmos 09e0352, standards/code-anchors.md"
  - "tlaplus/tlaplus, apalache-mc/apalache, tlaplus/tlapm, Z3Prover/z3, tudo-aqua/z3-turnkey sources and release API, fetched 2026-10-31"
fpf_patterns: []
---
# Domain analysis — formal-verifier, first product

This note validates the product specification of [[formal-verifier]] for its
first product (the image, the template model directory and the rules,
**Agreed** in [[D-013-the-first-product-is-the-image-the-template-and-the-rules]])
before the domain modeller formalises it. It treats every facet, requirement
and proposed decision as a hypothesis and records what the evidence says
about each. Facets of this analysis:

- [[domain-analysis-verifier-behaviour]] — what each bundled verifier
  actually reports, exit code by exit code, and what that means for judging.
- [[domain-analysis-model-walkthrough]] — one apme layer and two nomos
  models walked through the proposed manifest and rules, field by field.
- [[domain-analysis-discovery-model]] — entities, relationships, events,
  commands, actors, and the invariants.

**Status of this analysis: needs clarification.** No assumption is a
blocker for starting work; five requirements and six proposed decisions have
successors, two requirements and two decisions are new, and one question goes to the owner
([[OQ-004-how-a-judged-coverage-check-treats-actions-disabled-by-design]]).

## Problem classification (Cynefin)

**Domain: Complicated, with one Complex pocket. Confidence: medium.**

- The work is complicated: every hard part has a cause that analysis or a
  small experiment exposes. The verifiers are open source; their exit codes
  and messages are in their source; the arm64 build is a matter of which
  pieces compile. An expert can predict most outcomes, and where they cannot
  (Z3 4.8.9 on aarch64, Isabelle's heap build there), a time-boxed probe
  settles it. Good practice exists in pieces (apme's runner, nomos's
  checklist, `tlaplus/Examples`' CI) and has to be combined, not discovered.
- The Complex pocket is the standard itself: whether apme, nomos and outside
  adopters such as Petra take up the layout depends on use that has not
  happened. That pocket is outside the first product's acceptance probe, so
  it does not change how the first product is built; it changes how the
  standard is judged later (see Quality metrics).
- **What would change the classification.** If the arm64 TLAPS probe shows
  that proofs differ between platforms for reasons nobody can predict (solver
  nondeterminism, heap differences), that part moves to Complex and the
  answer becomes "probe and accept per platform", which is OQ-003's ground.
  If the owner makes outside adoption a goal of the first product, the whole
  problem moves towards Complex.

**Advocate reasoning.** Not run. The owner's prompt and the specification
fix the actors (Mira, Otto, Petra) and the core entity (one model directory
as checked); no competing reading of the domain appeared in the sources.

## Assumptions and verdicts

Each line: the assumption, its verdict, the evidence, and where it is
handled. Details are in the two evidence facets.

| # | Assumption in the specification | Verdict | Evidence | Handled by |
|---|---|---|---|---|
| A1 | A tool's outcome class can be read from its exit code | Invalidated | SANY exits 0 on a parse error unless `-error-codes`; tlapm exits 0 on a failed obligation unless `--strict`; Apalache exits 12 for every counterexample; TLC master exits 13 for an action-property violation | [[D-028-the-expected-outcome-vocabulary-read-from-exit-code-and-report]] |
| A2 | Every expected violation can be named from the tool's report | Partially invalidated | TLC names temporal properties only in the 1.8.0 line (1.7.4 prints "Temporal properties were violated."); Apalache numbers state invariants, apme's runner cannot tell several `--inv` apart | [[REQ-00031-check-with-apalache-naming-a-violation-only-when-the-report-identifies-it]], [[INV-00005-an-expected-violation-is-identifiable-from-the-tools-report]] |
| A3 | Pass-through can pass every argument unchanged and keep every write under `.build/` | Invalidated | TLC writes `states/` beside the specification and `*_TTrace_*` files; Apalache writes `_apalache-out/` in the working directory; tlapm writes `.tlacache`; the translator writes `<Spec>.old` and a `.cfg` | [[D-029-pass-through-adds-a-fixed-documented-set-of-defaults]], [[REQ-00033-keep-implicit-tool-output-in-scratch-and-write-as-the-directory-owner]] |
| A4 | Replacing the entrypoint process by the tool keeps signals and exit status | Partially invalidated | exit status yes; a tool as PID 1 gets no default signal action and reaps no orphans; tlapm starts back-end processes; a judged run needs a parent anyway | [[D-027-the-entrypoint-stays-the-parent-of-the-tool-it-starts]] |
| A5 | The image needs no shell at run time | Invalidated | `apalache-mc` is a bash launcher; Isabelle's tools and settings are bash scripts | [[D-027-the-entrypoint-stays-the-parent-of-the-tool-it-starts]] |
| A6 | Writing as the caller (`--user`) works for every tool | Partially invalidated | Isabelle keeps its user state under `$USER_HOME/.isabelle`; an arbitrary uid has no writable home; Docker Desktop on macOS masks ownership, so the defect appears first on Linux CI | [[REQ-00033-keep-implicit-tool-output-in-scratch-and-write-as-the-directory-owner]] |
| A7 | Every registry library can be on every tool's search path | Invalidated | Apalache's module lookup is fixed (working directory, spec directory, its own library, standard modules) and rewires only some Community Modules; TLAPS does not use TLC's Java overrides | [[D-034-the-registry-states-which-tools-each-library-serves]] |
| A8 | One image carries identical tools on both platforms | Partially invalidated | upstream tlapm ships Z3 4.8.9 x64 only; the arm64 Z3 the specification names is 5.3.3, six years newer; tlapm's Isabelle recipe has no Linux arm case | [[D-031-tlaps-for-arm64-uses-the-upstream-back-end-versions-built-from-source]] |
| A9 | Apalache's bundled Z3 runs on `linux/arm64` | Plausible, not verified | Apalache 0.47.3 "restores linux/arm64 support" (CHANGES.md); the z3-turnkey README's platform table shows no Linux AARCH64 | smoke suite (kept from the specification) |
| A10 | A sha256 pin on TLC `v1.8.0` pins a release | Invalidated | `v1.8.0` is force-moved and its assets deleted and re-uploaded on every push to master; the pinned bytes are build `2026.10.30.154139` of commit `090e85c` | [[D-030-a-rolling-upstream-build-is-pinned-by-its-build-tag-and-commit]] |
| A11 | The manifest covers apme and nomos with one gap (constant inheritance) | Invalidated | six further gaps found in the walk-through | [[domain-analysis-model-walkthrough]] |
| A12 | Every nomos model directory has a manifest (fourteen) | Invalidated | ten of fourteen; four are module-only dependencies of `process_hosting` | [[domain-analysis-model-walkthrough]] |
| A13 | A judged coverage check passes when every action is taken | Invalidated for layered models | apme switches whole layers off by constants, so a configuration's dead actions are by design | [[OQ-004-how-a-judged-coverage-check-treats-actions-disabled-by-design]] |
| A14 | The template's checks fit in two minutes on a two-core hosted runner | Unvalidated, and the measurement is wrong | hosted runners of public repositories have four vCPUs (GitHub docs); no timing exists | [[REQ-00034-the-template-checks-in-two-minutes-on-two-cpus]] |
| A15 | A link to a note is always a kadmos anchor | Invalidated outside kadmos repositories | nomos has no `.vault-root` at `51455e1` and links by repository path; Petra has no vault | [[D-032-model-links-follow-the-repositorys-documentation-form]] |
| A16 | The PlusCal staleness check needs nomos's normalisation in the translator's path | Partially invalidated | normalising both sides of the comparison gives the same verdict without rewriting the tool's output | [[REQ-00037-translate-pluscal-without-touching-other-files-and-detect-stale-translations]] |
| A17 | A simulation with a fixed seed is reproducible | Valid with one worker | TLC's default is one worker; with several, trace order is not fixed (inference, not run) | rule R13 stands; [[INV-00018-two-judged-runs-give-byte-identical-records]] |
| A18 | The licences of the mirrored tools are MIT, Apache-2.0 and BSD-2-Clause | Incomplete | the tlapm archive bundles a stripped Isabelle (with Poly/ML) and Z3, whose licences are not in that list | open challenge 4 below |
| A19 | apme's results reproduce under the 1.8.0 pin | Unvalidated (later horizon) | the master exit-code mapping sends action-property violations to 13; apme's runner was written against 1.7.4 | migration, not this product |

## Concerns with the owner's decisions

D-001 to D-013 stand. Where the evidence shows a real problem, one sentence:

- [[D-001-the-toolchain-is-go-with-kong-and-task]]: Go-only holds for this
  repository's code, but the image must contain bash, because Apalache's
  launcher and Isabelle are bash.
- [[D-004-the-tools-inside]] and
  [[D-006-standard-modules-first-and-a-library-registry]]: Community Modules
  are fully usable only in SANY and TLC; Apalache supports a rewired subset
  and TLAPS proves nothing about them.
- [[D-008-every-check-declares-its-expected-outcome]]: the discipline needs
  a rule that an expected violation must be one the tool's report can
  identify, or a deviation can hide behind an unnamed violation.
- [[D-009-one-full-public-docker-image-for-amd64-and-arm64]]: "identical"
  TLAPS on arm64 requires building Z3 4.8.9 and patching tlapm's Isabelle
  recipe, which no one upstream does.

## Proposed decisions D-014 to D-026: verdicts

| Decision | Verdict | Successor or note |
|---|---|---|
| [[D-014-the-image-entrypoint-is-a-small-go-binary]] | Partly wrong: exec-replace and "no shell" | [[D-027-the-entrypoint-stays-the-parent-of-the-tool-it-starts]] |
| [[D-015-one-text-protobuf-manifest-per-model-directory]] | Holds | — |
| [[D-016-the-manifest-lists-paths-and-two-directories-are-reserved]] | Holds only if modules resolve across listed directories | [[REQ-00036-resolve-modules-across-listed-directories-and-dependencies]] |
| [[D-017-a-check-names-a-configuration-file-on-disk]] | Holds; deadlock is a second source | [[D-033-a-tlc-checks-deadlock-setting-lives-in-its-configuration]] |
| [[D-018-the-expected-outcome-vocabulary]] | Incomplete and not readable as stated | [[D-028-the-expected-outcome-vocabulary-read-from-exit-code-and-report]] |
| [[D-019-held-and-active-are-declared-per-model]] | Holds | — |
| [[D-020-models-link-to-notes-by-code-anchor]] | Fails outside kadmos repositories; drops apme's per-check references | [[D-032-model-links-follow-the-repositorys-documentation-form]] |
| [[D-021-each-model-declares-its-counterexample-policy]] | Holds as structure; its option table needs corrections before the owner decides | section "Counterexamples" below |
| [[D-022-libraries-are-referenced-by-registry-name]] | "Every library on every tool's path" is false | [[D-034-the-registry-states-which-tools-each-library-serves]] |
| [[D-023-tools-are-pinned-in-one-file-and-mirrored]] | Holds; the mirror must be the source of record from the first build | consequence in D-030 |
| [[D-024-the-first-tool-pins]] | "v1.8.0" names no fixed build | [[D-030-a-rolling-upstream-build-is-pinned-by-its-build-tag-and-commit]] |
| [[D-025-tlaps-for-arm64-is-built-from-source]] | Leaves the Z3 version open, against REQ-00024 | [[D-031-tlaps-for-arm64-uses-the-upstream-back-end-versions-built-from-source]] |
| [[D-026-the-image-is-published-to-ghcr-with-immutable-version-tags]] | Holds; tag immutability is a release-process rule, not a registry guarantee (not verified) | — |

## Requirements: successors and additions

| New | Kind | Supersedes | Reason |
|---|---|---|---|
| [[REQ-00031-check-with-apalache-naming-a-violation-only-when-the-report-identifies-it]] | functional | [[REQ-00009-check-with-apalache]] | its third acceptance row asks for a name Apalache's report does not give |
| [[REQ-00032-pass-tool-outcomes-through-under-documented-defaults]] | functional | [[REQ-00014-pass-tool-outcomes-through-unchanged]] | faithful exit codes of SANY and tlapm report success on failure |
| [[REQ-00033-keep-implicit-tool-output-in-scratch-and-write-as-the-directory-owner]] | functional | [[REQ-00015-write-only-inside-the-model-directory-as-the-caller]] | "everything under `.build/`" contradicts unchanged arguments; HOME for Isabelle |
| [[REQ-00034-the-template-checks-in-two-minutes-on-two-cpus]] | quality | [[REQ-00030-the-template-checks-in-two-minutes]] | the named runner has four vCPUs |
| [[REQ-00035-report-constructs-no-holding-check-establishes]] | functional | — | apme's gate criterion has no rule in the standard |
| [[REQ-00036-resolve-modules-across-listed-directories-and-dependencies]] | functional | — | D-016's free layout needs it; apme's `configs/` extend `spec/` |
| [[REQ-00037-translate-pluscal-without-touching-other-files-and-detect-stale-translations]] | functional | [[REQ-00007-translate-pluscal-and-detect-stale-translations]] | the translator overwrites a `.cfg` and leaves `.old`; the third row rewrote tool output |

[[REQ-00005-report-tlc-coverage]] waits on OQ-004 and is not superseded.

## Constraints

### Primary constraint: reading outcomes faithfully

**What.** The judged run is the product's reason to exist (D-008), and it is
only as good as the reading of five tools whose reports disagree in shape:
four exit-code schemes, two of them reporting success on failure, one with a
single code for every counterexample, and violation names present in some
messages and absent in others ([[domain-analysis-verifier-behaviour]]).
**Why it is the constraint.** Every judged requirement (REQ-00019 to
REQ-00022, the template) passes through it; an error here turns a deviation
into a pass, the one outcome the owner forbids. **How the specification
addresses it.** Partially: it names apme's `-tool` parsing and the need for
class and name, but D-018 and REQ-00009 assume more than the tools report.
**Response.** D-028, INV-00005 and INV-00006, and a fixture suite per tool
and per outcome (Quality metrics).

### Secondary constraints

| Constraint | Type | Impact | Status |
|---|---|---|---|
| tlapm with arm64 back ends | Technical | the riskiest build of the cycle; Z3 and Isabelle recipes are x86-64 only | time-boxed (D-025, D-031); fallback OQ-003 |
| Upstream assets replaced in place (tla2tools, tlapm) | External | a pinned rebuild fails after the next upstream push | mirror as source of record (D-030) |
| Container process and file semantics | Technical | PID 1 signals, orphan back ends, root-owned files on Linux, no home for Isabelle | D-027, REQ-00033 |
| Tool output beyond the caller's arguments | Technical | litter in the model directory, overwritten `.cfg` | D-029, REQ-00033, REQ-00037 |
| Apalache on PlusCal translations | Technical | the generated `VARIABLES` carry no type annotations; the template's Apalache checks may need a separate entry module (not verified) | risk R5 |
| Base image glibc | Technical | a Z3 5.x arm64 binary needs glibc 2.38; Debian 12 has 2.36 | removed by D-031 if Z3 4.8.9 is built from source |

## Counterexamples: are the options decidable as written?

The owner must decide, per D-021, which policies the first product
implements, and later OQ-00032 for apme. The option table in
[[product-specification-model-rules]] is close to decidable; four
corrections are needed before the owner relies on it. This note does not
choose.

1. **nomos is not purely option (d).** Its model gate keeps no trace, but
   `scripts/hosting_vectors.py` reruns the 23 witness variants of
   `process_hosting` with `-dumpTrace json`, canonicalises the JSON (sorted
   keys) and compares it with the committed `vectors/process_hosting.json`
   on every CI run. That is option (b) applied to witnesses, kept outside
   the model directory. So "(b): nobody" is wrong, and a canonical form need
   not start from TLC's printed values: TLC's JSON dump is one, with the
   type loss issue #1467 records.
2. **The policy applies to contrasts and findings, not to every
   violation.** apme keeps 34 packages, exactly its 20 contrasts and 14
   findings; witnesses and probes are derived (`tla-models/README.md`). The
   table should say so, since a reader may take "kept" to mean every trace.
3. **(a) churns on tool upgrades, not only on model changes.** Any change of
   the TLC pin can reprint values and rewrite every kept package; the first
   such event is apme's move from 1.7.4 to the 1.8.0 line.
4. **(c) depends on the image being immutable.** A digest mismatch says the
   trace changed; seeing how needs the old trace, which only the old image
   and the old commit can derive. That holds under D-026 and D-030, and is
   lost if a version tag or a mirrored artefact ever moves.

## Quality metrics

Measure what the owner cares about: no false pass, the same verdict on both
platforms, and a rerun that matches.

| Outcome | Metric | Target | How to measure |
|---|---|---|---|
| No deviation is ever judged a pass | false passes over a mutation suite (a contrast whose violation is removed, a renamed property, a second property violated, a timeout) | 0 | fixture models per tool and outcome, run by the release pipeline on both platforms |
| Judging matches the tools | fixtures where the judged class and name equal the expected ones | 100% of the vocabulary × tools matrix | same suite |
| Platform parity | fields differing between the amd64 and arm64 records of the template and the fixtures, platform field excepted | 0 | release pipeline |
| Rebuild after upstream moves | a release rebuilt from its tag after upstream replaced an asset | succeeds from the mirror | scheduled rebuild of the latest release |
| Rerun reproduces | byte differences between two judged runs of the template | 0 | release pipeline |
| Petra's first verdict | wall time from pull to a passing template run, at two CPUs | ≤ 120 s after the pull | REQ-00034 |
| Clean working tree | files a judged run leaves outside `.build/`, or owned by root on a Linux runner | 0 | `git status` and `find -user 0` after the smoke suite |

Not metrics: the number of tools bundled, image pulls or stars. They grow
while a false pass goes unnoticed.

## Risks

| Risk | Likelihood | Impact | Mitigation |
|---|---|---|---|
| R1 — Z3 4.8.9 does not build on aarch64 with a current compiler | medium | TLAPS parity lost on arm64 | time box; OQ-003 fallback; record the build log as evidence |
| R2 — a TLC master build changes a message the judge parses | high over a year | judged outcomes flip silently | fixture suite on every pin change; D-030 makes a pin change explicit |
| R3 — Isabelle fails under an arbitrary uid | high without a writable home | every Isabelle proof fails on Linux CI | REQ-00033 (HOME and `ISABELLE_HOME_USER` under scratch) |
| R4 — `--strict` is not in the pinned tlapm build | low (issue #287 closed 2026-10-17, build of 2026-10-30) | judged proofs read success on failure | check the flag at image build; refuse the pin otherwise |
| R5 — Apalache cannot typecheck the template's PlusCal translation | medium | the template's Apalache checks need an entry module | decide in the template's design; not verified |
| R6 — two-minute budget missed at two CPUs | medium (four Apalache JVM start-ups, Isabelle start-up) | REQ-00034 fails | measure in week one |

## Recommendations

**Proceed with:** the image's verifier set; the manifest structure of D-015
and D-019; the template; the rules R1 to R31 read with the successors above;
the build pipeline of D-023 and D-026; the invariants of
[[domain-analysis-discovery-model]].

**Requires the owner:** OQ-004 (coverage); acceptance of the proposed
decisions D-027 to D-034; the counterexample policies for the first product
(D-021, with the corrections above); OQ-001 to OQ-003 as before.

**Do not build yet:** the judged coverage check (REQ-00005) until OQ-004 is
answered; the arm64 TLAPS layer before the Z3 4.8.9 probe has a result.

## Open challenges

1. [ ] The owner answers OQ-004.
2. [ ] A fixture per tool and per outcome is captured from the pinned builds
   before the judge is written; the messages quoted in
   [[domain-analysis-verifier-behaviour]] come from source, not from runs.
3. [ ] The Z3 4.8.9 and Isabelle `linux_arm` probe runs on an arm64 runner.
4. [ ] The licences inside the tlapm archive (Isabelle components, Poly/ML,
   Z3, Zenon, LS4) are listed before REQ-00028's licence directory is
   designed.
5. [ ] Whether Apalache can typecheck a PlusCal translation with
   annotations that survive retranslation.

## Next steps

When the owner has answered OQ-004 and ruled on D-027 to D-034, the domain
modeller formalises [[domain-analysis-discovery-model]] and gives each
invariant its predicate.

## Evidence

Every source, edition and fetch date is listed in the evidence sections of
[[domain-analysis-verifier-behaviour]] and
[[domain-analysis-model-walkthrough]]. Runner sizes: GitHub,
"Supported runners and hardware resources",
<https://docs.github.com/en/enterprise-cloud@latest/actions/reference/runners/github-hosted-runners>,
fetched 2026-10-31 via search: four vCPUs and 16 GB for `ubuntu-latest` and
`ubuntu-24.04-arm` in public repositories. No container was run and no tool
was executed in this session; the host has no Java runtime.
