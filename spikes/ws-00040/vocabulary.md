# Fact vocabulary v0

The relations the twenty rules of this spike speak about. Every relation is
a file `<name>.facts` of tab-separated rows, one fact per row, every value a
string; `facts/RELATIONS.tsv` states the same list for the loaders. The
extractor writes `none` for an absent value. Soufflé reads the files as
they are; SWI-Prolog (`rules/prolog/load.pl`), clingo (`bin/run_clingo.py`,
`bin/tsv2lp.py`) and Mangle (`mangle/main.go`) read the same files, so every
engine sees identical facts.

## Observed and claimed

An **observed** fact is written by the extractor from an artefact of the
repository. A **claimed** fact is what an agent asserts in a handoff. The
two never share a relation: a claim lives only in `handoff`, `handoff_scope`
and `claim`, and no extractor writes those; an observed relation never
names a handoff. A rule that trusts a claim must find an observed fact that
backs it (R13) and must not find one that contradicts it (R14).

`facts/real/` holds only observed facts, extracted from this checkout.
`facts/synthetic/` holds what the repository does not yet carry: every
claimed fact, and observed facts of kinds no artefact here has (run
records, a fairness assumption, a liveness property, a finding with a kept
counterexample). Every synthetic subject is named `synthetic/…`, `H-…`,
`C-…` or `run-…` so that it cannot be mistaken for a real one.

## Identifiers

| Entity | Identifier | Example |
| --- | --- | --- |
| note | the first `aliases` entry (the typed handle); a note without one is named by its vault path without `.md` | `INV-00015`, `concepts/formal-verifier/formal-verifier` |
| code anchor | its slug | `held-listing-reads-as-held` |
| check | `<unit>:<check id>` | `template:counter.mutex` |
| unit (model directory) | its path in the repository | `template` |
| fixture run | `<fixture>/<run name>` | `tlc-holds/plain` |

## Relations

Observed, from the vault (`docs/`, files git tracks; `docs/templates/` left out):

| Relation | Columns | Source |
| --- | --- | --- |
| `note` | id, subtype, status, home | frontmatter `subtype`, `status`; `home` is the first directory under `docs/` (`graveyard` for a buried note) |
| `note_file` | id, path | one row per file, so that a reused identifier is visible |
| `invariant` | id, status, severity | `status` prose / formal / checked / superseded; `severity`, or `unset` |
| `has_predicate` | id | an invariant with a `predicate` |
| `requirement` | id, kind | `kind` functional / quality |
| `fm_link` | src, key, dst | a frontmatter wikilink under `covers`, `exercises`, `implements`, `verifies`, `depends_on`, `supersedes`, `superseded_by`, `blocks`, `resolved_by`, `serves`, `related`, `options_decided_in`, resolved to a note id |
| `body_link` | src, dst | a wikilink in the body, resolved |
| `unresolved_link` | src, key, target | a wikilink that names no note (`key` is `body` for the body) |
| `anchored_by` | note, slug | the `anchored_by` list |

Observed, from code, protos, workflows, configuration (every tracked file
outside `docs/` and `spikes/`):

| Relation | Columns | Source |
| --- | --- | --- |
| `anchor` | slug, relation, target, heading, file, line | one `ariadne-kadmou[slug\|relation\|kadmos://oikos/<path>#<heading>]` comment; `target` is the note at `<path>`, or `missing:<path>` |
| `code_file` | file, kind | `go-test`, `go`, `proto`, `smoke-suite`, `testdata`, `ci`, `config` |

Observed, from model directories (`manifest.txtpb`, `*.cfg`, `*.tla`) and fixtures:

| Relation | Columns | Source |
| --- | --- | --- |
| `unit` | unit, status | the manifest's `status` |
| `construct` | unit, name | `constructs` |
| `check` | check, unit, tool, mode, module, config | one `checks` entry |
| `check_expect` | check, outcome, class, violates, kind | `expect.holding` or `expect.violation`; `kind` contrast / finding / witness / probe |
| `check_construct` | check, construct | `checks.constructs` |
| `check_property` | check, property, kind | the properties a check checks: the `INVARIANT(S)` (`invariant`) and `PROPERTY`/`PROPERTIES` (`temporal`) of its configuration, Apalache `inv` / `temporal` |
| `model_property` | config, property, kind | every configuration file, fixtures included |
| `spec_fairness` | unit, module, kind | a `WF_` / `SF_` in a module |
| `kept_counterexample` | check, file | `<unit>/counterexamples/<check id>.json` exists |
| `fixture_run` | run, tool, mode, class, exit | `fixtures/<f>/fixture.json` |
| `fixture_run_violates` | run, property | its `violates` |

Observed, but no artefact of this repository carries them yet (empty in
`facts/real/`, filled in `facts/synthetic/`):

| Relation | Columns | What would carry it |
| --- | --- | --- |
| `run` | run, check, outcome | a committed run record (`daidalos check` writes one to scratch; none is kept) |
| `assumption` | check, kind, text | a recorded assumption, such as the fairness a liveness check relies on; the manifest has no field for it |
| `cex_regression` | check, slug | a link from a kept counterexample to the test that replays it; no anchor relation or manifest field says so |

Claimed (only in `facts/synthetic/`):

| Relation | Columns | Meaning |
| --- | --- | --- |
| `handoff` | handoff, from, to, workstream | one handoff between agents |
| `handoff_scope` | handoff, kind, subject | what the handoff is about: an `invariant` or a `check` |
| `claim` | handoff, claim, kind, subject | one assertion: `invariant_checked`, `test_exists` (a slug), `run_passed` (a check), `counterexample_kept` (a check) |

## Derived relations the rules share

| Relation | Level | Meaning |
| --- | --- | --- |
| `evidenced(I)` | 1 | a `tests` or `evidences` anchor names I |
| `superseded(O, N)`, `superseded_tc(O, N)` | 1 | N supersedes O, directly or through a chain |
| `current(N)` | 1 | status not `superseded`, not in the graveyard, superseded by nothing |
| `established(I)` | 2 | I is `checked`, evidenced and current |
| `req_weak(R, I)` | 3 | a current scenario covers R and exercises I, and I is not established |
| `decided(N)` | 1 | a current decision reaches N, directly or through current decisions |
| `backed(H, C)` / `contradicted(H, C, why)` | 2–3 | an observed fact says the same as claim C / the opposite |
