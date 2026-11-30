# WS-00041 — Fact vocabulary v1

A proposal, not agreed: the vocabulary of facts the findings layer of
[D-077](../../docs/decisions/2026/11/D-077-findings-over-facts-about-the-artefacts-are-derived-with-mangle.md)
reasons over, for the half of
[OQ-010](../../docs/open_questions/OQ-010-which-engine-and-method-derive-findings-from-facts-about-the-artefacts.md)
that D-077 left open (the vocabulary, the extractors, the method). It
builds on vocabulary v0 of [`spikes/ws-00040/`](../ws-00040/vocabulary.md)
and on what that spike found the artefacts do not carry. Nothing here may
be built on until the owner accepts a decision; section 9 lists the
decisions.

**Why a spike file and not a vault note.** The vault has a template for an
agent proposal (`docs/templates/ai_proposal_template.md`, subtype
`agent-artifact`), but no home for one:
[`agent-contributions.md`](../../docs/standards/agent-contributions.md)
says that proposals "follow a project rule that is both stated and
validated", and [`PROJECT_AGENTS.md`](../../docs/PROJECT_AGENTS.md)
(Placement) states no home for `agent-artifact` notes, while
[`AGENTS.md`](../../docs/AGENTS.md) forbids an additional content hierarchy
the project does not define and validate. The proposal therefore lives
beside the spike it continues, in the layout of `spikes/ws-000NN/`. The work stream
is [WS-00041](../../docs/workstreams/2026/11/WS-00041-spike-a-vocabulary-of-facts-about-the-artefacts.md).
Only this proposal is kept in the tree; the relation and type tables and the
worked example it cites are in this directory at commit `dde75b3`, and the
files of `spikes/ws-00040/` at commit `80a5e70`.

**Evidence base.** daidalos at commit `9c5f6d4` (this checkout);
devbox-setup at `fba978e`, `roles/devbox/files/dot_ai/` and
`dot_claude/schemas/`; kadmos at `bdc2f93`, with CAD-FR-32 read from commit
`c6914f4` (on a working branch of kadmos, not yet on its master). Every
relation marked *yes* below names where the information is in one of these.

## What is here

| Path | What it is |
| --- | --- |
| `vocabulary-v1.md` | This proposal |
| `RELATIONS.tsv` | Every relation: name, arity, origin, typed columns (the four columns of v0's `RELATIONS.tsv`, which the v0 loaders read unchanged), then basis, world, whether carried today, source |
| `TYPES.tsv` | Every column type: identity form of each key, every enumeration's constants, the subtype order |
| `example/rules.mg` | The core derived relations, the three rules of section 10 and the gate, in Mangle syntax within the D-077 subset |
| `example/facts.py` | The worked example's facts: the final state and one variant per firing case |
| `example/check.py` | A sketch of the D-077 check of rules against the vocabulary, over `RELATIONS.tsv` and `TYPES.tsv` |
| `example/run.sh`, `example/run.txt` | Runs both on Mangle v0.7.0 through the ws-00040 driver; the output as printed |

## The design on one page

1. **A fact base is one snapshot.** One repository at one commit, read
   whole by the extractors, plus what the layer is given from outside the
   tree: run records, test-run streams, handoff files. The first part is
   complete by construction; the second never is.
2. **Four origins.** OBSERVED facts are written by an extractor, CLAIMED
   facts come from an agent's handoff, DERIVED facts come from rules, and
   REFERENCE facts are tables of method that ship with the vocabulary
   (which property kind a tool can check, which counterexample kinds need
   a regression). No agent writes OBSERVED, DERIVED or REFERENCE facts;
   the loader refuses a file for a derived relation.
3. **Observed has a basis.** *Declared* facts are extracted from authored
   artefacts (frontmatter, manifests, anchors); *produced* facts from
   artefacts a tool writes or bytes the extractor hashes (kept
   counterexamples, run records, test runs, file digests); *layer* facts
   say what the extractor read. An agent's handoff claim and an agent's
   frontmatter edit are both authored; only produced facts are independent
   of the agents, and a rule that backs an evidential claim must reach one.
4. **Narrow relations, no sentinel.** An entity relation carries the key
   and the attributes every instance has; each optional attribute is a
   relation of its own, whose absence means "not stated". v0's `none` is
   gone. Which frontmatter keys are present at all is a fact
   (`note_key`), so "stated empty" and "not stated" differ.
5. **Opaque, typed keys.** Every identity is a string the extractor forms
   by a fixed rule; no rule builds, splits or names one. Every column has
   a type; the rule check refuses a variable that joins two incompatible
   types and a constant outside its column's enumeration.
6. **Closed and open families.** Negation over the snapshot is sound.
   Negation over runs, test runs or handoffs needs a guard fact saying
   that family was read; without it a rule derives `undecided`, never a
   finding, and the gate answers `incomplete`, never `accept`.
7. **A frozen core under the rule packs.** About forty derived relations
   (`note_current`, `run_current`, `inv_evidenced`, `claim_backed`, …) are
   declared in the vocabulary with fixed meaning and their own
   fires/quiet tests. Packs derive their own relations as
   `<pack>__<name>` and read only the core, the base and packs they
   declare.

Counts in `RELATIONS.tsv`: 62 observed relations (30 carried today, 19
partly, 13 not), 11 claimed (4 partly, 7 not), 7 reference, 44 derived
(core and outputs).

## 1. Entities and their identity

Two mentions are the same entity exactly when the extractor forms the same
key. The key rules answer the three identity defects ws-00040 found
(identifiers not unique by construction, notes without a typed handle,
check ids unique only in their model directory).

| Entity | Key type | Key form | Why this and not another |
| --- | --- | --- | --- |
| Snapshot | `Repo`, `Commit` | `owner/name`, 40 hex digits | one fact base per checkout; the pair is the scope of every closed fact |
| File | `Path` | repository-relative, `/` separator | git's own identity of a tracked file |
| Note | `NoteId` | frontmatter `note_id`, verbatim | present on all 302 notes of the vault and unique (counted on this checkout); it survives a rename and a retention move to `archive/` or `graveyard/`, which a path does not; a handle (`INV-00017`) is a name, kept in `note_handle`, and a reused handle is a finding, not a merge |
| Invariant, requirement, scenario, workstream, decision, assumption | `InvNote`, `ReqNote`, … | the note's `note_id` | subtypes of `NoteId`: the same strings, but two different subtypes never join (section 7) |
| Code anchor | `Slug` | the slug | unique per repository by kadmos `standards/code-anchors.md`; a duplicate shows as two `anchor_site` rows, not two anchors |
| Unit (model directory) | `UnitPath` | the unit's path | the manifest's identity (`proto/daidalos/model/v0/manifest.proto`, message `Manifest`; D-070) |
| Check | `CheckKey` | `<unit>:<check id>` | check ids are unique only within a manifest; kept as v0 formed it |
| Construct | `ConstructKey` | `<unit>:<name>` | names unique within a manifest |
| TLA+ definition | `DefKey` | `<module path>#<name>`, of the module that defines it | a cfg names a property by name; the name resolves through `EXTENDS`/`INSTANCE` to exactly one module (INV-00021); anchors stand above definitions (D-073), so the definition, not the cfg line, is what an invariant is evidenced by |
| Run | `RunId` | sha256 of the run record's bytes | a record has no id and no time; two judged runs of one commit in one image give the same bytes (INV-00018), and are then one observation |
| Test | `TestKey` | `<runner>:<package>.<TestFunc>[/<subtest>]` | the name the runner reports (test2json `Package` and `Test`) |
| Test run | `TestRunId` | sha256 of the sorted (package, test, action) triples, times dropped | test2json streams carry times; the result set does not |
| Handoff | `HandoffId` | the agent's invocation id | `metadata.invocation_id` of devbox `dot_claude/schemas/se_output.schema.json`, a UUID |
| Claim | `ClaimId` | `<handoff>/<n>`, n its position from 1 | claims have no identity of their own |
| Rule | `RuleId` | `<pack>.<name>` | rules are named by pack, not by a global number (v0's R01–R20 do not scale to hundreds) |

Keys are local to the snapshot's repository. A fact about another
repository (a vault this one depends on, a consumer project) waits for the
decision where the layer lives (section 9, O9).

## 2. Relations

Every relation, with its origin, the basis and world of an observed one,
whether the artefact carries it today, and the source. The same list is
`RELATIONS.tsv`; this section adds what must change for each *partly* and
*no*. A *partly* that says "format yes, not kept" means the declared
protobuf has the field but no file reaches an extractor.

### 2.1 Snapshot and coverage (observed, basis layer)

| Relation | Columns | Today | Source, or what must change |
| --- | --- | --- | --- |
| `src_snapshot` | repo, commit | yes | `git rev-parse HEAD` of the checkout |
| `src_extractor` | name, version | yes | the extractor's build |
| `src_runs_ingested` | unit | no | daidalos (the layer): written when it reads a unit's run records |
| `src_testruns_ingested` | commit | no | daidalos (the layer): written when it reads a test-run stream for the commit |
| `src_handoffs_ingested` | workstream | no | daidalos (the layer): written when it reads a workstream's handoff files |

### 2.2 Files (observed, produced, closed)

| Relation | Columns | Today | Source |
| --- | --- | --- | --- |
| `file` | path, kind | yes | `git ls-files`; `testdata` by Go's directory convention (ws-00040's R11 needed it) |
| `file_digest` | path, sha256 | yes | sha256 of the tracked bytes, computed by the extractor |

### 2.3 Vault notes (observed, declared, closed)

| Relation | Columns | Today | Source, or what must change |
| --- | --- | --- | --- |
| `note` | note, subtype, status | yes | `docs/**/*.md` frontmatter `note_id`, `subtype`, `status` (`unset` when empty, as on the roadmap plan) |
| `note_handle` | note, handle | yes | `aliases` |
| `note_path` | note, path | yes | the file |
| `note_retention` | note, retention | yes | `retention` |
| `note_key` | note, key | yes | every frontmatter key present |
| `note_link` | src, key, dst | partly | `covers`, `exercises` (scenario template), `implements`, `verifies`, `depends_on` (workstream template), `supersedes`, `superseded_by`, `blocks`, `resolved_by`, `related`, resolved to note ids. **No:** `holds_under` (daidalos vault: invariant template and schema delta) and `decides` (kadmos: the decision template is kadmos's; a request like CAD-FR-32) |
| `note_link_unresolved` | src, key, text | yes | a wikilink that names no note |
| `note_body_link` | src, dst | yes | body wikilinks |
| `note_anchored_by` | note, slug | yes | `anchored_by` |
| `req_kind` | note, kind | yes | requirement `kind` |
| `ws_agent` | note, role | yes | workstream `agent` (`docs/templates/workstream_template.md`) |

### 2.4 Invariants and assumptions (observed, declared, closed)

| Relation | Columns | Today | Source, or what must change |
| --- | --- | --- | --- |
| `inv_predicate_stated` | note | yes | invariant `predicate`, non-empty (`docs/templates/invariant_template.md`) |
| `inv_severity` | note, severity | yes | invariant `severity` |
| `inv_kind` | note, kind | **no** | daidalos vault: key `property_kind: safety \| bounded-response \| liveness` in the invariant template and the schema delta; devbox `domain_modeller.md` writes it (section 5) |
| `inv_response_bound` | note, bound | **no** | daidalos vault: key `response_bound`, required with `bounded-response` |
| `asm_kind` | note, kind | **no** | daidalos vault: a new subtype `assumption` with home `assumptions/<yyyy>/<mm>/ASM-NNNNN-<slug>.md`, key `assumption_kind: fairness \| fault-admitted \| fault-excluded \| bound`, status `proposed \| agreed \| withdrawn` |

### 2.5 Code anchors (observed, declared, closed)

| Relation | Columns | Today | Source, or what must change |
| --- | --- | --- | --- |
| `anchor` | slug, relation, target | yes | `ariadne-kadmou[...]` lines in tracked files outside `docs/`, e.g. `internal/listing/listing_test.go:102`; target resolved to a note id |
| `anchor_heading` | slug, heading | yes | the reference's `#heading` |
| `anchor_site` | slug, path, line | yes | file and line of every declaration |
| `anchor_unresolved` | slug, address | yes | a reference that names no note (v0 wrote `missing:<path>` into the target column) |
| `anchor_on_test` | slug, test | partly | the next non-anchor line is `func TestX`: true for most of the 86 test-file anchors (`internal/listing/listing_test.go:102–103`); a file-header anchor (`internal/supply/source_test.go:3`) binds to no test. The extractor is to be written |
| `anchor_on_definition` | slug, def | partly | D-073 admits an anchor above a named definition, `THEOREM`, `LEMMA` or `ASSUME`; `internal/validation` checks module anchors; no model file carries one (`template/*.tla`) |
| `anchor_on_check` | slug, check | partly | D-073 admits one above a check object of `daidalos.jsonc`; `template/` still has `manifest.txtpb` and none |
| `anchor_deferred` | slug, successor | **no** | kadmos: CAD-FR-32 (`requests/2026/11/29/daidalos/CAD-FR-32-…`, commit `c6914f4`) asks for the declaration that an anchor stays on a replaced note on purpose, naming the successor |

### 2.6 Models (observed, closed)

| Relation | Columns | Basis | Today | Source, or what must change |
| --- | --- | --- | --- | --- |
| `model_unit` | unit, status | declared | yes | manifest `status` (`template/manifest.txtpb`) |
| `model_module` | module, unit | produced | yes | the unit's `.tla` files |
| `model_definition` | def, module, form | declared | partly | named definitions of a module (`template/Counter.tla:107` `MutualExclusion ==`); a faithful reading needs SANY's tree, a textual one is approximate |
| `model_def_shape` | def, shape | declared | partly | the syntactic class of a definition (`state-predicate`, `action`, `temporal-safety`, `temporal-liveness`, `fairness`); textual heuristics over `<>`, `~>`, `WF_`, `SF_` until a SANY-based reader exists |
| `model_construct` | construct, unit | declared | yes | manifest `constructs` |
| `model_check` | check, unit, tool, mode, module | declared | yes | manifest `checks` |
| `model_check_config` | check, config | declared | yes | `checks.config` |
| `model_check_expects_holding` | check, class | declared | yes | `expect.holding` |
| `model_check_expects_violation` | check, class, kind | declared | yes | `expect.violation.class`, `.kind` |
| `model_check_violates` | check, def | declared | partly | `expect.violation.violates`: the name yes; its resolution to a definition needs module resolution |
| `model_check_establishes` | check, construct | declared | yes | `checks.constructs` |
| `model_check_property` | check, def, role | declared | partly | cfg `INVARIANT(S)` and `PROPERTY(PROPERTIES)` (`template/Counter.cfg`), `apalache.inv`, `apalache.temporal`, `apalache.assertion`; names yes, resolution partly |
| `model_check_uses` | check, def | declared | partly | the definitions the check's specification reaches (`SPECIFICATION Spec` → `Spec == Init /\ [][Next]_vars`), so that encoded fairness and fault steps are visible; needs SANY |
| `model_check_constant` | check, name, value | declared | partly | cfg `CONSTANTS`; Apalache `cinit` cannot be read without evaluation |
| `model_check_note` | check, ref | declared | yes | `checks.notes` |
| `model_check_note_target` | check, note | declared | partly | `checks.notes` that is a `kadmos://` address, resolved |

`fixture_run` and `fixture_run_violates` of v0 are not here: they describe
daidalos's own capture fixtures, no rule read them, and they belong in a
daidalos-specific pack if one wants them.

### 2.7 Kept evidence (observed, produced, closed)

| Relation | Columns | Today | Source, or what must change |
| --- | --- | --- | --- |
| `kept_cex` | check, state, path, trace | partly | `template/counterexamples/<id>.json` with `traceSha256` (e.g. `df32ca1b…1696` for `counter.mutex.no-lock`), all read as `approved`; daidalos implementation: D-071's `approved/` and `unreviewed/` are decided and not built (no Go code names them) |
| `kept_cex_source` | check, path, sha256 | yes | `provenance.source` of the kept file (`proto/daidalos/evidence/v0/provenance.proto`) |
| `kept_vector` | check, path, cex_trace | partly | `daidalos.vector.v0.Vector.counterexample_trace_sha256` exists; `approved/<id>.scenario.json` (D-071) is written by nothing yet |
| `kept_vector_claim` | check, document, claim | partly | `Vector.claim_ref`; same state |

### 2.8 Runs (observed, produced, open)

| Relation | Columns | Today | Source, or what must change |
| --- | --- | --- | --- |
| `run` | run, unit, succeeded | partly | `RunRecord.succeeded` (`proto/daidalos/evidence/v0/run_record.proto`); format yes, not kept: `check` writes the record to scratch. The record names the model, not the unit path; the layer maps one to the other |
| `run_origin` | run, origin | no | daidalos (the layer): `gate` when it ran `check` itself, `ci` when a CI job's artefact, `workspace` otherwise |
| `run_check` | run, check, verdict | partly | `CheckResult.verdict`; format yes, not kept |
| `run_observed` | run, check, class | partly | `CheckResult.observed.outcome_class`; format yes, not kept |
| `run_kept` | run, check, outcome | partly | `CheckResult.kept.outcome`; format yes, not kept |
| `run_source` | run, path, sha256 | **no** | daidalos format: `RunRecord` has no source digests, so no rule can tell a run of this snapshot from a run of an older one. An additive field (the `Provenance.source` list the kept counterexample already carries) closes it; `buf breaking` allows an added field |

### 2.9 Tests and test runs (observed)

| Relation | Columns | Basis, world | Today | Source, or what must change |
| --- | --- | --- | --- | --- |
| `test` | test, runner, path, line | declared, closed | partly | `func TestX` in `*_test.go`; no extractor reads it; Python tests not covered |
| `testrun` | run, origin | layer, open | no | daidalos (the layer): a test2json stream it read |
| `testrun_snapshot` | run, commit | layer, open | no | daidalos (the layer); test2json carries no commit, so the producer of the stream states it |
| `testrun_result` | run, test, result | produced, open | no | test2json `Action` `pass`/`fail`/`skip`; no stream is kept |
| `testrun_replayed` | run, test, check, trace | produced, open | **no** | daidalos: a replay helper for tests that drive an implementation along a vector, logging the check key and the vector's `counterexample_trace_sha256` into the test's output, where test2json carries it (section 6) |

Runs are bound to the snapshot by source digests, test runs by commit:
a model check reads a few known files, a test binary reads the whole
module.

### 2.10 Handoffs and claims (claimed, open)

| Relation | Columns | Today | Source, or what must change |
| --- | --- | --- | --- |
| `handoff` | handoff, role | partly | devbox `se_{lang}_output.json`, `metadata.agent` and `metadata.invocation_id`; the file is optional (`skills/structured-output/SKILL.md`: "Structured output is OPTIONAL"); no other agent writes one |
| `handoff_commit` | handoff, commit | no | the proposed `daidalos.handoff.v0` (section 3) |
| `handoff_receives` | handoff, prior | no | same |
| `handoff_workstream` | handoff, workstream | no | same |
| `handoff_scope_note` | handoff, note | no | same |
| `handoff_scope_check` | handoff, check | no | same |
| `claim_note` | claim, handoff, kind, note | partly | `se_output` `requirements_implemented[].id` and `domain_compliance.invariants_implemented[].id`; but these are the plan's `FR-n` and the domain model's `INV-n`, not vault handles |
| `claim_check` | claim, handoff, kind, check | no | the formal model writer reports runs in `model_report.md` prose (`skills/tla-plus/SKILL.md` §10) |
| `claim_test` | claim, handoff, kind, test | no | test writers report Confirmed / Not reproduced in prose (`skills/agent-communication/SKILL.md`, Proving a Review Finding) |
| `claim_path` | claim, handoff, kind, path | partly | `se_output` `files_changed` |
| `claim_cites` | claim, type, key | partly | `se_output` `verification_evidence` (command, exit code), which the schema itself calls "self-reported … NOT independently verified" |

Claims are split by the type of their subject so that every column is
typed (section 7); one claim id spans them.

### 2.11 Reference tables (shipped with the vocabulary)

| Relation | Rows |
| --- | --- |
| `ref_kind_checkable(kind, role, tool)` | safety: invariant on TLC and Apalache, temporal on TLC, theorem on TLAPS; bounded-response: invariant on TLC and Apalache, temporal on TLC; liveness: temporal on TLC, theorem on TLAPS. **No** liveness row for Apalache: it refuses fairness and reported a TLC-violated liveness property as holding (`spikes/ws-00039/README.md`, Q4) |
| `ref_kind_testable(kind)` | safety, bounded-response: a passing test is never evidence of liveness |
| `ref_asm_polarity(kind, polarity)` | fairness, fault-excluded, bound: `restricts`; fault-admitted: `admits` |
| `ref_regression_required(kind, level)` | finding: model and code; contrast, witness, probe: model |
| `ref_claim_class(kind, class)` | per claim kind: `evidential`, `artefactual` or `attestation` (section 3) |
| `ref_check_strength(tool, mode, strength)` | TLC exhaustive: instance; TLC simulate: example; Apalache check: bounded; TLAPS prove: proof. An Apalache inductive check cannot be told from a bounded one by tool and mode alone (partly) |
| `rule(rule, pack, severity, subject)` | one row per rule, from its pack's header |

A reference table makes a policy data: changing which counterexamples need
a code regression is a row, not an edit of a rule.

### 2.12 Core derived relations

Declared in the vocabulary, defined once (`example/rules.mg`, lines 4–51,
and three beside the rules that first need them), each with its own fires and quiet case.
A rule uses these instead of re-deriving them.

| Relation | Meaning |
| --- | --- |
| `note_superseded`, `note_superseded_tc`, `note_is_superseded` | one note replaces another, directly or through a chain |
| `note_current` | retention `active`, status not `superseded`, replaced by nothing |
| `note_agreed` | an assumption that is `agreed` and current |
| `inv_holds_under` | the invariant's `holds_under` link |
| `file_exists`, `run_bound`, `run_stale`, `run_admissible`, `run_current` | a run is current when it carries source digests, every one equals the snapshot's, and its origin is `gate` or `ci` |
| `check_passed_now`, `check_failed_now` | a current run's verdict |
| `testrun_admissible`, `testrun_current`, `test_passed_now`, `testrun_ingested_now` | the same for test runs, bound by commit |
| `inv_property` | a definition anchored `evidences` on the invariant's `#Statement` |
| `inv_check_raw`, `check_encodes`, `inv_check_overassumes`, `inv_check_underfaults`, `inv_check_sound` | a holding check of an active model passed now on a property of the invariant, of a role and tool its kind admits, assuming no more and omitting no fault than the invariant holds under (section 5) |
| `inv_test_evidence` | a test anchored `tests` on `#Statement` passed now, for a kind a test can evidence |
| `inv_evidence_any`, `inv_rests_on_proposed`, `inv_evidenced`, `inv_evidenced_provisionally` | evidence exists; it rests on an assumption not yet agreed, or does not |
| `inv_unit`, `inv_unobserved` | the units whose checks bear on an invariant; whether their runs were read |
| `check_strength` | the strength of a check's evidence |
| `cex_violates_inv`, `cex_model_regressed`, `cex_code_regressed` | section 6 |
| `claim_any`, `claim_checkable`, `claim_backed`, `claim_provisional`, `claim_contradicted`, `claim_unobservable` | section 3 |

Outputs: `finding(rule, severity, subject, detail)`,
`undecided(rule, subject, family)`, `gate(workstream, verdict)` and
`missing(handoff, what, subject)` (v0's M1). Only the gate pack reads
`finding` and `undecided`.

### 2.13 What must change, by repository

- **daidalos, formats.** `daidalos.evidence.v0.RunRecord` gains the source
  digests (additive). `daidalos.model.v0.Projection` is admitted on
  `KIND_FINDING` and `KIND_CONTRAST`, so that a flaw's trace becomes a
  vector (the message's comment says widening is not breaking). A new
  `daidalos.handoff.v0` (section 3). Under D-069, the vocabulary itself
  becomes a protobuf package (decision O1).
- **daidalos, implementation.** D-071's `approved/` and `unreviewed/`; the
  layer's ingestion of run records and test2json streams with their
  origin; a replay helper for vector-driven tests; the extractors for
  definitions, `model_check_uses` and test functions, which want SANY's
  tree and `go/parser` rather than text.
- **daidalos vault.** Invariant keys `property_kind`, `response_bound`,
  `holds_under`; the subtype `assumption` with its home and template; the
  schema deltas PROJECT_AGENTS.md already says are not written.
- **kadmos.** `decides` on a decision (the decision template is
  distributed by kadmos); the deferred-anchor declaration of CAD-FR-32.
- **devbox-setup.** Every agent of the pipeline emits a handoff file at
  completion; the domain expert and modeller write vault invariant notes
  where the project has a vault, not only the `INV-n` tables of
  `domain_analysis.md` and `domain_model.md`; the formal model writer
  writes `evidences` anchors (it does: `skills/tla-plus/SKILL.md` §2),
  `implements` anchors on fairness and fault definitions, and the
  assumption notes; the test writers emit `test-passes` and
  `defect-confirmed` claims.

## 3. Claims and observations

### 3.1 Three things an agent can leave behind

- A **claim** is an assertion in a handoff: "check K holds", "test T
  passes", "INV-n is checked". It is evidence of nothing.
- A **declaration** is an authored artefact: an invariant's `status:
  checked`, a manifest's expected outcome, a code anchor. The extractor
  observes it faithfully, but an agent wrote it; frontmatter is as
  agent-authored as a handoff.
- A **production** is what a tool wrote or the extractor computed: a kept
  counterexample (written only by the tool, INV-00032, and refused when
  its digest does not match its trace), a run record, a test2json stream,
  a file digest.

The owner's rule "a claim must be backed by an observation" holds in the
stronger form "backed by a production" for every claim that asserts a
result, because backing a claim by a declaration the same agent wrote
proves only that it wrote twice. The same pattern judges declarations
that assert a result: `status: checked` is judged as a claim is (rule 1,
section 10).

### 3.2 The shape of a handoff

Proposed as `daidalos.handoff.v0`, declared in protobuf (D-069), emitted
by each devbox agent as its JSON mapping at completion, next to the
artefacts it already writes in `{PLANS_DIR}/…` (`skills/agent-communication/SKILL.md`,
Artifact Registry). The markdown stays the human-readable deliverable; no
claim is ever parsed from prose.

```proto
message Handoff {
  string schema = 1;              // "daidalos.handoff.v0"
  string invocation_id = 2;       // HandoffId
  string agent = 3;               // AgentRole, the agent's `name`
  string commit = 4;              // the commit the work stands on
  repeated string receives = 5;   // invocation ids of the handoffs consumed
  string workstream = 6;          // kadmos address of the workstream note
  repeated Subject scope = 7;     // what the handoff is about
  repeated Claim claim = 8;       // in order; ClaimId = invocation_id/position
}
message Subject {
  oneof subject {
    string note = 1;   // kadmos address or handle; resolved to a note id
    string check = 2;  // <unit>:<check id>
    string test = 3;   // <runner>:<package>.<Test>
    string path = 4;
  }
}
message Claim {
  ClaimKind kind = 1;
  Subject subject = 2;
  repeated Citation cites = 3;    // where to look; never authority
  string statement = 4;           // prose for people; rules do not read it
}
message Citation {
  oneof citation { string run_record = 1; string test_run = 2; string command = 3; }
}
```

The receiver of a handoff is not a field: agents run one-shot, and the
next invocation names what it consumed in `receives`. Until devbox emits
the file, an adapter can map `se_output.json` onto it: `files_changed` to
`file-changed`, `domain_compliance.invariants_implemented` to
`inv-implemented` where the id is a vault handle, `verification_evidence`
to citations.

### 3.3 Claim kinds

| Kind | Subject | Class | Backed by | Contradicted by | Emitted by |
| --- | --- | --- | --- | --- | --- |
| `inv-stated` | note | artefactual | the note exists, subtype invariant, status at least `prose` | — | domain-expert |
| `inv-formalised` | note | artefactual | status `formal` or later, `inv_predicate_stated`, `inv_kind` | — | domain-modeller |
| `assumption-proposed` | note | artefactual | an assumption note, status `proposed` or `agreed` | status `withdrawn` | formal-model-writer |
| `check-holds` | check | evidential | `check_passed_now` | `check_failed_now` | formal-model-writer |
| `check-violates-as-expected` | check | evidential | `check_passed_now` on a check expecting a violation | `check_failed_now` | formal-model-writer |
| `cex-kept` | check | evidential | `kept_cex(…, "approved", …)` | an `unreviewed` file for the check | formal-model-writer |
| `inv-checked` | note | evidential | `inv_evidenced`; provisional with `inv_evidenced_provisionally` | status below `checked` | formal-model-writer, a test writer |
| `inv-implemented` | note | artefactual | an `implements` anchor on the note in a non-test file | — | software-engineer-* |
| `requirement-implemented` | note | artefactual | an `implements` anchor on the requirement | — | software-engineer-* |
| `file-changed` | path | artefactual | the file exists (a change against the handoff's commit needs a second snapshot: out of v1) | — | software-engineer-* |
| `test-exists` | test | artefactual | `test` | — | test writers |
| `test-passes` | test | evidential | `test_passed_now` | a current `fail` | test writers |
| `cex-replayed` | check | evidential | `cex_code_regressed` with the approved trace's digest | — | test writers |
| `defect-confirmed` | test | evidential | a test run of the handoff's commit in which the test fails | the test passes there | test writers |
| `review-no-blocking` | workstream | attestation | nothing can back a judgement; required by the gate | a blocking finding in scope | code-reviewer |

### 3.4 The pattern that ties a claim to its evidence

For every claim kind the claims pack has:

1. one or more `claim_backed(C)` clauses, whose bodies reach a produced
   relation when the class is `evidential`;
2. zero or more `claim_contradicted(C, why)` clauses;
3. one `claim_unobservable(C, family)` clause per open family the backing
   reads, guarded by that family's `src_*_ingested`;
4. the shared rules `claim.unbacked` (blocking; neither backed, nor
   provisional, nor unobservable, nor contradicted), `claim.contradicted`
   (blocking) and `undecided("claim.unbacked", C, family)`.

The rule check enforces 1 and 3 as meta-rules over the parsed packs:
every `evidential` kind in `ref_claim_class` has a backing clause, and
each such clause depends, through the core, on at least one relation whose
basis is `produced`. A claim whose evidence another claim cites is still
backed only by the evidence; `claim_cites` helps the layer find a record,
and a cited record that is not admissible (origin `workspace` at the gate)
does not back anything.

## 4. The closed-world assumption

Datalog reads every absent fact as false. That is right for some absences
and wrong for others; v1 makes the difference part of the vocabulary.

- **Closed families.** Everything the extractor reads from the tracked
  tree of the snapshot: notes, anchors, models, kept evidence, files and
  their digests. The extractor reads every tracked file, so a missing
  anchor is an absent anchor. `world = closed` in `RELATIONS.tsv`.
- **Open families.** Runs, test runs, handoffs and claims come from
  outside the tree and may simply not have been given to the layer.
  `world = open`. Each family has a guard: `src_runs_ingested(unit)`,
  `src_testruns_ingested(commit)`, `src_handoffs_ingested(workstream)`.
- **The guard rule.** The rule check refuses a negated atom of an open
  relation, or of a derived relation that reads one (openness propagates
  through derivation), unless the same body holds the family's guard
  positively. The complementary rule, with the guard negated, derives
  `undecided(rule, subject, family)` instead of the finding.
- **The gate is three-valued.** `reject` with any blocking finding in
  scope; `incomplete` with no blocking finding but an `undecided` in
  scope, or no review attestation; `accept` otherwise. Unknown never
  becomes accept (decision O10).
- **Not stated is not "none".** An optional attribute is its own relation
  and its absence means "not stated". Where the difference between "stated
  empty" and "not stated" matters (an invariant that states it holds
  under no assumption, against one that never said), `note_key(note,
  "holds-under")` is present for the first and absent for the second.
  An empty `status` is `unset`, an enumerated constant, not an absence.
- **Proposed is a state, not an absence.** Three places carry it:
  note statuses (`proposed` decisions, requirements, scenarios and
  assumptions are not authoritative: `note_agreed` is false for them);
  evidence that rests on a proposed assumption is
  `inv_evidenced_provisionally`, never `inv_evidenced`, so a `proposed`
  property is never reported as verified, as `formal_model_writer.md`
  forbids; and every claim is proposed until a rule backs it.

## 5. Property kind and assumptions

### 5.1 Where they are stated, and by whom

| What | Where | Written by | When |
| --- | --- | --- | --- |
| The property kind (`safety`, `bounded-response`, `liveness`) | invariant frontmatter `property_kind` | domain-modeller; the domain-expert may state it at `prose` | required from `formal` on |
| The response bound | invariant `response_bound` | domain-modeller | with `bounded-response` |
| An assumption (fairness, an admitted or excluded environment fault, a bound) | its own `assumption` note, `assumption_kind`, `status: proposed` | formal-model-writer, transcribing the question it put in `model_requirements.md` and the answer it continues with | when the model needs it |
| That the assumption is agreed | `status: agreed`, after an accepted decision whose `decides` names it | the owner's decision; an agent edits the status after it | before the invariant is `checked` without qualification |
| That an invariant holds under it | invariant `holds_under: [[ASM-…]]` | domain-modeller, or the formal model writer with the modeller's agreement | at `formal` |
| That a model encodes it | an `implements` anchor on the assumption, above the definition that encodes it (`Fairness == WF_vars(Next)`, a crash step) | formal-model-writer | with the model |

The architect, to whom the formal model writer addresses environment
faults and fairness (`skills/tla-plus/SKILL.md` §2), has no write tools
(`agents/architect.md`, "CRITICAL: Read-Only"); its answer reaches the
vault through the formal model writer's assumption note and the owner's
decision, never directly.

### 5.2 Why assumptions have a polarity

The two kinds of assumption bend evidence in opposite directions. A
fairness condition, an excluded fault or a bound **restricts** the
behaviours a model explores: a check that assumes one the invariant does
not hold under proves less than the invariant says (`inv_check_overassumes`).
An admitted fault **enlarges** them: a model that omits a fault the
invariant must survive proves the invariant in a kinder world than the
agreed one (`inv_check_underfaults`). `ref_asm_polarity` states the
direction per kind, and `inv_check_sound` requires both directions to
match. An excluded fault needs no artefact in the model; only an admitted
one, and a restricting fairness, have a definition to anchor.

### 5.3 Kind against tool

`ref_kind_checkable` admits a check as evidence of an invariant only when
the property's role (from the cfg or the Apalache option it was given
under) and the tool can establish that kind. A liveness invariant
checked through Apalache is refused as evidence by data, not by a rule
that names Apalache, which is what ws-00039 Q4 requires. A bounded-response
property written as an invariant over a step counter is admitted to both
model checkers. `model_def_shape` gives a second, observed reading of the
same thing (a definition with `<>` or `~>` anchored to a `safety`
invariant is a finding), once a reader for it exists.

## 6. Counterexample to regression

### 6.1 Model level

A counterexample becomes a model-level regression when a check expects
the violation, keeps an approved counterexample, and a current admissible
run matched it.

| Step | Fact |
| --- | --- |
| A holding check is violated; the tool writes `unreviewed/<id>.counter-example.json` (D-071) | `kept_cex(K, "unreviewed", path, digest)` |
| The author declares the check `violation`, kind `finding`, with `notes` naming the problem card, and runs `--update-kept` | `model_check_expects_violation(K, class, "finding")`, `model_check_note_target(K, pc)`, `kept_cex(K, "approved", path, D)` |
| A run judges it | `run_check(R, K, "pass")`, `run_kept(R, K, "matched")`, `run_source(R, …)` |
| Derived | `cex_model_regressed(K, D)` when `run_current(R)` |

### 6.2 Code level

A counterexample becomes a code-level regression when a test drives the
implementation along that very trace and passes, and the test is anchored
to the invariant the trace violates.

| Step | Fact |
| --- | --- |
| The check declares a projection; `--update-kept` writes `approved/<id>.scenario.json` with the counterexample's digest | `kept_vector(K, path, D)`. Today only a `witness` may project; a `finding` and a `contrast` need the widening of section 2.13 |
| The violated property is anchored to the invariant | `model_check_violates(K, P)`, `inv_property(I, P)` → `cex_violates_inv(K, I)` |
| A test replays the vector through the replay helper, anchored `tests` on `#Statement` | `anchor(S, "tests", I)`, `anchor_on_test(S, T)` |
| An admissible test run at the snapshot passes it and logs the replay | `testrun_result(X, T, "pass")`, `testrun_replayed(X, T, K, D)` |
| Derived | `cex_code_regressed(K, D, I)` |

The digest `D` joins the two levels: when `--update-kept` rewrites the
counterexample, a replay of the earlier trace no longer counts, and the
case `r2_old_replay` of `example/run.txt` is that finding.
`ref_regression_required` says which kinds need which level; as proposed,
a `finding` needs both and the other kinds only the model level.

The replay link is runtime-observed on purpose: a kadmos anchor can only
address a note (`standards/code-anchors.md`, Declaration), so a static
"this test replays that check" would need a second anchor vocabulary,
and a static declaration would still not show that the replay ran.

### 6.3 An anchor on a replaced note (CAD-FR-32)

```
anchor_replaced__on(S, N, M) :- anchor(S, R, N), note_superseded_tc(N, M), note_current(M).
anchor_replaced__any(S) :- anchor_replaced__on(S, N, M).
anchor_replaced__declared(S, M) :- anchor_deferred(S, M).
finding("anchor_replaced.undeclared", "blocking", S, M) :- anchor_replaced__on(S, N, M), !anchor_replaced__declared(S, M).
finding("anchor_replaced.deferred", "pending", S, M) :- anchor_replaced__on(S, N, M), anchor_replaced__declared(S, M).
finding("anchor_replaced.declaration-stale", "warning", S, M) :- anchor_deferred(S, M), !anchor_replaced__any(S).
```

`pending` is a severity that the gate does not block on and that a
workstream's "done" can (a pack decision). Until kadmos answers CAD-FR-32,
`anchor_deferred` is empty, and the first rule would report the three
honest anchors ws-00040 found (`INV-00017`, `SC-00014`, `SC-00015`) as
blocking; it runs at `warning` until then (decision O11). These four
lines were not run.

## 7. Naming and typing conventions

### 7.1 Relation names

- Lowercase ASCII, words joined by `_`: the identifier form Soufflé,
  SWI-Prolog, clingo and Mangle all accept. No dots, no capitals, no
  Mangle-only syntax in names.
- A vocabulary relation starts with its namespace: `src_`, `file`,
  `note_`, `inv_`, `asm_`, `req_`, `ws_`, `anchor_`, `model_`, `kept_`,
  `run_`, `test_`, `testrun_`, `handoff_`, `claim_`, `check_`, `cex_`,
  `ref_`, `rule`. `refine_` and `conform_` are reserved for refinement and
  implementation conformance (OQ-008), with no relation in them yet; their
  subjects (units, definitions, journals of `daidalos.journal.v0`) already
  have keys.
- A pack-derived relation is `<pack>__<name>`: the double underscore is
  the only place it appears, so a reader sees at once that `gate__scope`
  belongs to the gate pack and `note_current` to the vocabulary. Pack
  names never equal a namespace.
- Outputs are exactly `finding`, `undecided`, `gate`, `missing`.

Mangle's `Package` declarations would give the same separation inside the
engine; they were read, not run, in ws-00040, and names keep a move to
another engine a translation (decision O13).

### 7.2 Constants and types

- Every enumerated constant is a string, lowercase, hyphenated: a
  protobuf enum value's name without its type prefix
  (`KIND_FINDING` → `"finding"`, `VIOLATION_CLASS_INVARIANT_VIOLATED` →
  `"invariant-violated"`), a frontmatter value as written
  (`in-progress`), a frontmatter key with `_` turned into `-`
  (`superseded_by` → `"superseded-by"`). One rule, no exceptions. Mangle's
  name constants (`/finding`) are not used: they are Mangle's alone
  (decision O4).
- Every column has a type from `TYPES.tsv`. Key types are opaque and have
  a subtype order (`InvNote` under `NoteId` under `Subject`); value types
  are `Text`, `Int`, `Sha256`; every enumeration is closed and listed.
- `Int` columns (lines) are loaded as numbers; everything else as
  strings. Counts are made by aggregation, never stored.

### 7.3 What a rule may and may not do

- It reads base relations, core derived relations, its own pack's and
  those of packs it declares; never `finding` or `undecided`, except the
  gate pack.
- It never uses an anonymous variable (D-077), and never negates an atom
  with an unbound variable (Mangle refuses it; a helper relation names
  the projection, as `claims__unobservable` does).
- It never builds, splits or compares a key except for equality, and
  never names one as a constant: a rule is about every entity. Constants
  stand only in enumerated columns, in a `RuleId`, and in a finding's
  `detail`.
- It negates an open relation only beside its guard (section 4).
- It builds strings only for a finding's `detail`, with
  `fn:string:concat`; clingo cannot, so a pack meant to stay portable
  puts the parts in separate columns of a pack relation instead.
- It counts with `fn:group_by` and defines the zero row explicitly over
  the key's domain (`…_or_zero`, as in ws-00040).
- It uses no arithmetic in a recursive head (the non-terminating case of
  ws-00040 Q4 (c)).

### 7.4 What the rule check refuses

The check D-077 assigns to daidalos, over the parsed rules and the
vocabulary: an unknown relation; a wrong arity; a constant outside its
column's enumeration; a constant in a key column; an anonymous variable;
a variable bound to two types neither of which is the other's ancestor;
a negated open relation without its guard; a pack reading a pack it does
not declare; an evidential claim kind without a backing clause that
reaches a produced relation; a rule without a fires and a quiet case. The
first six are sketched in `example/check.py` and ran: on `rules.mg` it
reports nothing, and on a mutant with `"savety"` for `"safety"` and a test
key joined with a note it reports three errors, while Mangle runs the
same mutant without a word and the gate accepts (`example/run.txt`, last
two sections).

### 7.5 Stability

- The vocabulary has a revision. Within v1 a change is additive: a new
  relation, a new enumerated constant, a new reference row. A relation
  never changes arity or meaning; a new attribute is a new relation,
  which the narrow form of section 1 makes cheap. A removal or a change
  of meaning is v2.
- Core derived relations have frozen meanings and their own tests; a
  hundred rules that read `run_current` change together when it changes,
  so it changes only with a revision.
- Policy lives in reference tables, so most changes of method are rows.

## 8. From v0 to v1

| v0 | v1 | Change | Reason |
| --- | --- | --- | --- |
| `note(id, subtype, status, home)` | `note(note, subtype, status)`, `note_handle`, `note_retention` | split, re-keyed | the handle is not unique by construction (ws-00040 R10); `note_id` is; `home` was standing in for retention |
| `note_file(id, path)` | `note_path(note, path)` | renamed | a reused handle is now two notes with one handle, not one note with two files |
| `invariant(id, status, severity)` | `note(…, "invariant", status)`, `inv_severity` | split | status is the note's; severity optional |
| `has_predicate(id)` | `inv_predicate_stated` | renamed | namespace |
| `requirement(id, kind)` | `req_kind` | renamed | namespace |
| `fm_link(src, key, dst)` | `note_link` | renamed, keys hyphenated, two keys added | `holds-under`, `decides` |
| `body_link`, `unresolved_link`, `anchored_by` | `note_body_link`, `note_link_unresolved`, `note_anchored_by` | renamed | namespace |
| `anchor(slug, relation, target, heading, file, line)` | `anchor`, `anchor_heading`, `anchor_site`, `anchor_unresolved` | split | a duplicate slug becomes visible as sites; `none` and `missing:` sentinels removed |
| — | `anchor_on_test`, `anchor_on_definition`, `anchor_on_check`, `anchor_deferred` | new | what an anchor stands above is what it evidences; CAD-FR-32 |
| `code_file(file, kind)` | `file`, `file_digest` | renamed, digest added | runs bind to the snapshot by digest |
| `unit`, `construct`, `check_construct` | `model_unit`, `model_construct`, `model_check_establishes` | renamed | namespace |
| `check(check, unit, tool, mode, module, config)` | `model_check`, `model_check_config` | split | `config` is TLC-only; no `none` |
| `check_expect(check, outcome, class, violates, kind)` | `model_check_expects_holding`, `model_check_expects_violation`, `model_check_violates` | split | a oneof is two relations; `violates` is absent for a deadlock |
| `check_property(check, property, kind)` | `model_check_property(check, def, role)` | renamed, re-keyed | "kind" now means the property kind; the property is a definition key |
| `model_property(config, property, kind)` | dropped | — | per-configuration facts without a check are fixture concerns |
| `spec_fairness(unit, module, kind)` | `model_def_shape(def, "fairness")`, `model_check_uses`, `implements` anchors | replaced | fairness matters per check and per assumption, not per module |
| `kept_counterexample(check, file)` | `kept_cex(check, state, path, trace)`, `kept_cex_source` | extended | approval state (D-071) and the digest that joins the regression levels |
| `fixture_run`, `fixture_run_violates` | dropped | — | daidalos's own capture fixtures; no rule read them |
| `run(run, check, outcome)` | `run`, `run_origin`, `run_check`, `run_observed`, `run_kept`, `run_source` | split | a record judges many checks; verdict and observed class differ; trust and currency need origin and sources |
| `assumption(check, kind, text)` | `asm_kind` on an assumption note, `holds_under`, `implements` anchors | replaced | an assumption is shared by invariants and stated by the owners, not per check |
| `cex_regression(check, slug)` | `cex_model_regressed`, `cex_code_regressed`, `testrun_replayed` | replaced | two levels, joined by the trace digest, observed at run time |
| `handoff(handoff, from, to, workstream)` | `handoff`, `handoff_commit`, `handoff_receives`, `handoff_workstream` | split | one-shot agents have no "to"; the commit says what a claim stood on |
| `handoff_scope(handoff, kind, subject)` | `handoff_scope_note`, `handoff_scope_check` | split by type | typed columns |
| `claim(handoff, claim, kind, subject)` | `claim_note`, `claim_check`, `claim_test`, `claim_path`, `claim_cites` | split by type | typed columns; citations |
| derived `evidenced`, `established` | `inv_test_evidence`, `inv_check_sound`, `inv_evidenced`, `inv_evidenced_provisionally` | replaced | evidence now depends on kind, assumptions and currency |
| derived `superseded`, `superseded_tc`, `current` | `note_superseded`, `note_superseded_tc`, `note_current` | kept, renamed | |
| derived `decided` | dropped | — | followed body links; replaced by `decides` once it exists |
| derived `backed`, `contradicted` | `claim_backed`, `claim_contradicted`, `claim_provisional`, `claim_unobservable` | extended | closed-world handling |
| `finding/4`, `gate/2`, `missing/3` | kept, `undecided/3` added; `gate` is now per workstream | changed | three-valued gate |

## 9. Decisions for the owner

| # | Decision (O = owner's choice, not a vault decision number) | Options | Recommendation |
| --- | --- | --- | --- |
| O1 | How the vocabulary is declared | (a) `RELATIONS.tsv` and `TYPES.tsv` are the declaration; (b) a protobuf package `daidalos.facts.v1`, one message per relation, enums for enumerations, the TSV generated | **(b)**: D-069 says every format is declared in protobuf; `buf breaking` (today run by `task proto:breaking` and CI for `model/v0` only) extended to the package then enforces section 7.5, and the rule check reads enumerations from the descriptors |
| O2 | A note's identity | (a) `note_id`; (b) the handle; (c) the path | **(a)**: the only one unique by construction and stable across moves |
| O3 | Key form | (a) readable keys and a static type check; (b) kind-prefixed keys (`check:…`) | **(a)**: a prefix turns a wrong join from wrong rows into no rows, both silent; only the check catches it |
| O4 | Enumerated constants | (a) hyphenated strings from proto names; (b) Mangle name constants | **(a)**: the common subset of D-077 |
| O5 | Where kind and assumptions are stated | (a) invariant keys plus an `assumption` subtype, model linked by `implements` anchors; (b) all in the manifest per check; (c) free text in the invariant body | **(a)**: an assumption is shared and agreed by the owner, which a per-check field cannot express |
| O6 | Which runs count as observed | (a) only runs the gate itself started; (b) gate and CI, bound by source digests; (c) any record found | **(b)**, with `workspace` records accepted for the handoff aid and never by the gate |
| O7 | The code-level replay link | (a) runtime replay record via a test helper, digest-bound; (b) a static anchor relation `replays` (a kadmos change, and anchors address only notes); (c) join on the vector's `claim_ref` only | **(a)** |
| O8 | Projection for flaws | (a) admit `project` on `finding` and `contrast`; (b) a separate replay format | **(a)**: non-breaking by the message's own comment |
| O9 | Who owns the handoff format, and where the layer's keys reach | (a) `daidalos.handoff.v0`, emitted by devbox agents, keys local to one repository; (b) a devbox JSON schema extending `se_output`; (c) claims parsed from markdown | **(a)**, revisited when the layer's home is decided |
| O10 | What an unknown does at the gate | (a) `incomplete`, not accepted; (b) accepted with a warning | **(a)** |
| O11 | Anchors on replaced notes before CAD-FR-32 is answered | (a) `warning` until kadmos settles the declaration, then `blocking` without it; (b) a daidalos-local declaration now | **(a)**: a local form would have to be migrated to kadmos's |
| O12 | Which counterexample kinds need a code regression | (a) `finding` only; (b) `finding` and `contrast`; (c) every kind | **(a)**, as a row of `ref_regression_required` that can grow |
| O13 | Rule-pack separation | (a) name prefixes `<pack>__`; (b) Mangle `Package` | **(a)** now; (b) not run in any spike |
| O14 | Who moves an invariant to `checked` | (a) an agent edits the frontmatter and a rule judges it in both directions; (b) the layer derives the status and the field becomes a mirror | **(a)**: the vault rules make status authored |

### The strongest argument against this design

The guarantee the design sells is that claims are backed by observations
an agent cannot write. But almost every observation it can make today is
a declaration an agent wrote: frontmatter, manifests, anchors. The
independent part, the produced facts that back a result (run records
bound to the snapshot, test runs, replays, handoffs to compare them
with), is exactly the part no artefact carries: of the 62 observed
relations, the 13 not carried and most of the 19 partly carried are in
runs, tests, kept evidence and the readers that need SANY. Until changes
land in three repositories, the rules that matter for acceptance run only
on synthetic facts, as ws-00040's did, and the names and shapes fixed now
are fitted to artefacts that do not yet exist. A smaller v1, limited to
what is carried plus run records with source digests, would fix fewer
names on guesses. Against that: the gaps are the reason for the layer,
and leaving the vocabulary silent about them would let the first rules
treat declarations as evidence.

## 10. Worked example

One invariant through the pipeline, on the template's real model and with
every vault, test, run and handoff subject synthetic (named `syn-…`, `H…`,
`INV-90001`). In the real template `counter.mutex.no-lock` is a
`contrast`; here it is the trace of a flaw, kind `finding`. The digests
of `template/Counter.tla`, `Counter.cfg`, `Counter_nolock.cfg` and the
trace digest `df32ca1b…1696` are those of the checkout.

### 10.1 The facts each step adds

**1. Domain expert** writes INV-90001, "at most one process is in the
critical section at any time", `status: prose`.

```
note("syn-inv-1", "invariant", "prose").  note_handle("syn-inv-1", "INV-90001").
note_retention("syn-inv-1", "active").  inv_severity("syn-inv-1", "critical").
handoff("H1", "domain-expert").  handoff_workstream("H1", "syn-ws-1").
claim_note("H1/1", "H1", "inv-stated", "syn-inv-1").
```

**2. Domain modeller** adds the predicate and the kind; the invariant holds
under the assumption, proposed in step 3, that no process stops inside the
critical section.

```
note("syn-inv-1", "invariant", "formal").  inv_predicate_stated("syn-inv-1").
inv_kind("syn-inv-1", "safety").  note_link("syn-inv-1", "holds-under", "syn-asm-1").
claim_note("H2/1", "H2", "inv-formalised", "syn-inv-1").
```

**3. Formal model writer** anchors `MutualExclusion` (`template/Counter.tla:107`)
to `#Statement`, writes the assumption note, and checks. The first design,
without the lock, violates the holding check: the tool keeps the trace as
unreviewed; the writer declares the check a `finding`, naming problem card
PC-90001, and runs `--update-kept`. The design with the lock holds.

```
anchor("counter-mutual-exclusion", "evidences", "syn-inv-1").
anchor_heading("counter-mutual-exclusion", "Statement").
anchor_on_definition("counter-mutual-exclusion", "template/Counter.tla#MutualExclusion").
note("syn-asm-1", "assumption", "proposed").  asm_kind("syn-asm-1", "fault-excluded").
model_check("template:counter.mutex", "template", "tlc", "exhaustive", "template/Counter.tla").
model_check_expects_holding("template:counter.mutex", "holds").
model_check_property("template:counter.mutex", "template/Counter.tla#MutualExclusion", "invariant").
model_check_expects_violation("template:counter.mutex.no-lock", "invariant-violated", "finding").
model_check_violates("template:counter.mutex.no-lock", "template/Counter.tla#MutualExclusion").
model_check_note_target("template:counter.mutex.no-lock", "syn-pc-1").
kept_cex("template:counter.mutex.no-lock", "approved", "…/counter.mutex.no-lock.json", "df32ca1b…1696").
run("syn-run-2", "template", "true").  run_origin("syn-run-2", "ci").
run_check("syn-run-2", "template:counter.mutex", "pass").
run_check("syn-run-2", "template:counter.mutex.no-lock", "pass").
run_kept("syn-run-2", "template:counter.mutex.no-lock", "matched").
run_source("syn-run-2", "template/Counter.tla", "8dcaeba8…698d").   # and the two cfgs
src_runs_ingested("template").
note("syn-inv-1", "invariant", "checked").
claim_check("H3/1", "H3", "check-holds", "template:counter.mutex").
claim_check("H3/2", "H3", "cex-kept", "template:counter.mutex.no-lock").
claim_note("H3/3", "H3", "inv-checked", "syn-inv-1").
```

At this point `inv_evidenced_provisionally("syn-inv-1")` holds and rule 1
reports `inv.checked-provisional` as a warning (case `r1_proposed_asm`).
The owner accepts a decision that `decides` the assumption, and an agent
moves it to `agreed`:

```
note("syn-dec-1", "decision", "accepted").  note_link("syn-dec-1", "decides", "syn-asm-1").
note("syn-asm-1", "assumption", "agreed").
```

**4. Planner and engineer** implement the lock (not shown: their claims
are `inv-implemented` and `file-changed`, backed by an `implements` anchor
and the file).

**5. Test writer** writes a test that replays the flaw's vector against the
implementation and asserts that the implementation never lets both
processes in; CI runs it at the snapshot.

```
test("go:example.org/counter.TestNoLockScenarioIsRefused", "go", "internal/counter/counter_test.go", 41).
anchor("counter-no-lock-scenario-refused", "tests", "syn-inv-1").
anchor_heading("counter-no-lock-scenario-refused", "Statement").
anchor_on_test("counter-no-lock-scenario-refused", "go:example.org/counter.TestNoLockScenarioIsRefused").
testrun("syn-testrun-1", "ci").  testrun_snapshot("syn-testrun-1", "9c5f6d4a…7401").
testrun_result("syn-testrun-1", "go:…TestNoLockScenarioIsRefused", "pass").
testrun_replayed("syn-testrun-1", "go:…TestNoLockScenarioIsRefused", "template:counter.mutex.no-lock", "df32ca1b…1696").
src_testruns_ingested("9c5f6d4a…7401").
claim_check("H5/1", "H5", "cex-replayed", "template:counter.mutex.no-lock").
claim_test("H5/2", "H5", "test-passes", "go:…TestNoLockScenarioIsRefused").
```

**6. Code reviewer** attests:

```
handoff("H6", "code-reviewer").  handoff_workstream("H6", "syn-ws-1").
claim_note("H6/1", "H6", "review-no-blocking", "syn-ws-1").
```

**7. Acceptance.** With `src_handoffs_ingested("syn-ws-1")`, the gate
derives `gate("syn-ws-1", "accept")`: every claim is backed, the
invariant is evidenced by a sound current check and by a test, and the
flaw is regressed at both levels.

### 10.2 Three rules

In Mangle syntax within the D-077 subset; every variable named, every
constant enumerated, every negated open relation guarded. The core
relations they read are in `example/rules.mg`, lines 4–51, with
`inv_unit`, `inv_unobserved` and `testrun_ingested_now` beside the rule
that first needs each.

**Rule 1 — a declared `checked` needs sound, current evidence** (the
claim pattern applied to a declaration; kind and assumptions included):

```
evidence__declared_checked(I) :- note(I, "invariant", "checked"), note_current(I).
finding("inv.checked-unevidenced", "blocking", I, "declared checked; no sound, current evidence") :-
  evidence__declared_checked(I), !inv_evidenced(I), !inv_evidenced_provisionally(I), !inv_unobserved(I).
finding("inv.checked-provisional", "warning", I, A) :-
  evidence__declared_checked(I), inv_evidenced_provisionally(I), inv_holds_under(I, A), !note_agreed(A).
undecided("inv.checked-unevidenced", I, "runs") :-
  evidence__declared_checked(I), !inv_evidenced(I), !inv_evidenced_provisionally(I), inv_unobserved(I).
```

**Rule 2 — a flaw's counterexample is a regression at both levels**:

```
regress__needs(C, L) :- model_check_expects_violation(C, Class, K), ref_regression_required(K, L).
regress__model_any(C) :- cex_model_regressed(C, D).
regress__unit_observed(C) :- model_check(C, U, Tool, Mode, M), src_runs_ingested(U).
finding("cex.no-model-regression", "blocking", C, "no current run matched the approved counterexample") :-
  regress__needs(C, "model"), !regress__model_any(C), regress__unit_observed(C).
finding("cex.no-code-regression", "blocking", C, I) :-
  regress__needs(C, "code"), cex_model_regressed(C, D), cex_violates_inv(C, I),
  !cex_code_regressed(C, D, I), testrun_ingested_now().
undecided("cex.no-code-regression", C, "testruns") :-
  regress__needs(C, "code"), cex_model_regressed(C, D), cex_violates_inv(C, I),
  !cex_code_regressed(C, D, I), !testrun_ingested_now().
```

**Rule 3 — a claim is backed, contradicted, or undecided** (the general
pattern of section 3.4; the backing clauses and `claim_checkable` are in
`example/rules.mg`, lines 79–95):

```
claims__unobservable(C) :- claim_unobservable(C, F).
claims__contradicted(C) :- claim_contradicted(C, W).
finding("claim.unbacked", "blocking", C, K) :-
  claim_checkable(C, K), !claim_backed(C), !claim_provisional(C), !claims__unobservable(C), !claims__contradicted(C).
finding("claim.contradicted", "blocking", C, W) :- claim_contradicted(C, W).
undecided("claim.unbacked", C, F) :- claim_checkable(C, K), !claim_backed(C), claim_unobservable(C, F).
```

### 10.3 What running them gave

`example/run.sh` ran the rules on Mangle v0.7.0 through the ws-00040
driver (one line changed so that it prints `undecided`), on the final
state and on one variant per firing case. Output in `example/run.txt`:

| Case | What changes | Result |
| --- | --- | --- |
| `final` | — | `gate accept`, no finding: every rule quiet |
| `r1_proposed_asm` | the assumption still `proposed` | `inv.checked-provisional` (warning); accept |
| `r1_wrong_kind` | the invariant is declared `liveness` | `inv.checked-unevidenced`, and the claim `inv-checked` unbacked; reject |
| `r1_stale_run` | `Counter.tla` changed after the run | the run is stale: no model regression, `check-holds` and `cex-replayed` unbacked; the test still evidences the invariant, so rule 1 is quiet; reject |
| `r1_unevidenced` | the same, and the replay test fails | rule 1 fires, with every claim it rests on; reject |
| `r1_undecided` | no run records given, and the test run has no result for the test | rule 1, the model-level rule and the claims that rest on runs are `undecided`; `test-passes`, whose test run was read and lacks the test, is a finding; reject |
| `r2_old_replay` | the replay is of an earlier trace | `cex.no-code-regression`, `cex-replayed` unbacked; reject |
| `r3_failed_run` | the holding check's current run failed | `claim.contradicted`; reject |

The vocabulary check accepts all 83 rules of `rules.mg` and refuses the
mutant three times; Mangle runs the mutant silently and the gate accepts.

## Sources and limits

- Read in this repository at `9c5f6d4`: `docs/AGENTS.md`,
  `docs/PROJECT_AGENTS.md`, `docs/standards/note-lifecycle.md`,
  `docs/standards/agent-contributions.md`, `docs/templates/*` (invariant,
  scenario, workstream, proposal), D-071, D-073, D-077, OQ-008, OQ-009,
  OQ-010, `INV-00017`, `INV-00033`; `proto/daidalos/{model,evidence,vector,journal,trace}/v0/`;
  `template/` (manifest, cfgs, `Counter.tla`, kept counterexamples);
  `spikes/ws-00039/README.md`; `spikes/ws-00040/` (README, vocabulary,
  `RELATIONS.tsv`, rules, facts, the Mangle driver). Counted here: 302
  notes, all with a unique `note_id`; subtype and status values per
  subtype; 86 anchors in Go test files, most directly above a test
  function.
- Read in devbox-setup at `fba978e`, `roles/devbox/files/`:
  `dot_ai/agents/` (domain expert, domain modeller, architect, formal
  model writer, implementation planner, both engineers, both test
  writers, code reviewer), `dot_ai/skills/tla-plus/SKILL.md`,
  `dot_ai/skills/agent-communication/SKILL.md`,
  `dot_ai/skills/structured-output/SKILL.md` (in part),
  `dot_claude/schemas/se_output.schema.json`, `dss_output.schema.json`.
- Read in kadmos: `standards/code-anchors.md` at `bdc2f93`; CAD-FR-32 at
  `c6914f4`.
- Run: the three rules, the core and the gate on Mangle v0.7.0 on eight
  fact sets; the vocabulary check sketch on the rules and on one mutant.
  Not run: the CAD-FR-32 rules of section 6.3; any extractor (every fact
  of the example was written by `example/facts.py`); the other three
  engines; the meta-rules of sections 3.4 and 7.4 beyond the six the
  sketch implements.
- Assumed, not verified: that test2json carries a line a test logs, as the
  replay helper needs (it carries test output as `output` events); that
  a SANY-based reader can give `model_check_uses` and `model_def_shape`
  (no such reader exists here).
