---
note_id: "20261110120000047"
created: 2026-11-10
language: en
type: meta
subtype: decision
retention: buried
aliases:
  - "D-047"
status: superseded
supersedes: []
superseded_by:
  - "[[D-071-evidence-is-kept-by-approval-state-in-approved-and-unreviewed]]"
authorship: agent
assistant: claude-fable-5-1
---
# D-047: One protobuf family carries traces, evidence, vectors and journals, and the tools' native formats are converter inputs

## Decision

This repository owns four protobuf packages, every one with the suffix
`v0` ([[D-045-every-schema-package-carries-the-suffix-v0-and-the-image-starts-at-0-1-0]])
and every one declared as [[D-002-every-format-is-declared-in-protobuf]]
requires. Their consumers are apme, nomos and the bindings of nomos's
designs. Field spellings are the engineers'; the content below is what each
package must carry.

| Package | Messages | What it is |
|---|---|---|
| `<name>.trace.v0` | `Value` — one of bool, int (with a bigint form outside int64), string, model value, set, sequence or tuple, record, function, unserializable; a canonical form over which equality is decided, and a sha256 over the canonical JSON. `State {index, action {name, location, params}, vars}`, every variable in full, no diff against the previous state. `Trace {meta, params, vars, states, loop_to, stuttering}`. | the one trace form every tool's output converts into |
| `<name>.evidence.v0` | `Provenance {model, check id, config, module, sources[] {path, sha256}, tool {name, version, sha256, banner}, image, platform}`. `Counterexample {provenance, kind, claim, options, violated[], counts, trace}` — a superset of apme's `apme.tlamodels.v1.CounterexamplePackage`; the kept file of [[D-046-the-trace-of-every-expected-violation-is-kept-in-the-repository-and-written-only-by-the-tool]]. `RunRecord` — a superset of apme's `results.proto`; the record of [[REQ-00020-write-the-record-of-a-run]] and the Published Language of Judging in [[D-035-the-first-products-domain-is-four-bounded-contexts]]. | what a judged run leaves behind |
| `<name>.vector.v0` | `Vector {name, situation: Value, stimulus, steps[] {event: Value, observation: Value}, observable_outcome, rationale, claim_refs[] {document, invariant}, provenance}` — nomos's `nomos.hosting.v1.HostingVector` generalised, without the Arche vocabulary (its `EventKind`, `Observation` and the other enumerations). | a scenario derived from a witness check |
| `<name>.journal.v0` | `Journal {provenance {binding, commit, run id}, events[] {seq, clock, action {name, params}, updates: map<string, Value>, correlation {request_id, correlation_id, causation_id, trace_id, span_id, attributes}}}`. | the trace of an implementation, for validation against the model |

- A `Vector` is written from a witness check when the manifest declares,
  on that check, `project {event_var, observation_var, hide[]}`: the
  variable whose value is each step's event, the variable whose value is
  each step's observation, and the variables left out. This closes gap G7
  of [[domain-analysis-model-walkthrough]].
- A `Journal` is laid out as the trace-validation work of Cirstea, Kuppe,
  Loillier and Merz and of CCF lays out its traces — one event per line
  with a clock, the updates to specification variables and the event — so
  that a later `validate-trace` command, through a TraceSpec module, reads
  it without re-layout. The vocabulary of events is nomos's.
- The tools' native formats are inputs of converters into these messages,
  never formats a consumer reads: TLC's `-tool` output and its
  `-dumpTrace json`, Apalache's ITF, TLC's `*_TTrace_*.tla`, TLC's
  `-coverage` report and tlapm's report. Each converter ships conformance
  vectors "document → message", on the pattern of devbox-setup's
  `itf.proto` with its `itf_vectors.txtpb`; a new tool pin that breaks a
  vector is caught before it corrupts a record ([[D-030-a-rolling-upstream-build-is-pinned-by-its-build-tag-and-commit]]).
- Ownership. formal-verifier owns the four packages and the converters.
  nomos owns the Arche vocabulary (`EventKind`, `Observation`, the OTel
  attributes, the telemetry receipt), the projection from `Vector` to
  `nomos.hosting.v1` and the membership check of a vector against its
  model. A binding owns the journal emitter and the replay driver.
- Migration, in the migration horizon of
  [[D-013-the-first-product-is-the-image-the-template-and-the-rules]]: apme
  converts its thirty-four packages into `Counterexample`; nomos replaces
  the TLC call of `scripts/hosting_vectors.py` with the toolkit's `check`
  on a model whose witness checks declare `project`.
- Stages ([[D-049-the-first-product-is-delivered-in-four-stages-with-spikes-beside-them]]):
  the `trace` and `evidence` schemas are fixed in M2 and written by the
  judge in M3; `vector` is an option of a witness check in M3; `journal`
  is fixed as a schema in M2 and has no writer in the first product;
  `validate-trace` is the next horizon.

## Rationale

The owner's decision. Three repositories read three native formats today:
apme parses TLC's `-tool` output into string-valued states, nomos
canonicalises TLC's JSON dump by hand, and the devbox prototype types
Apalache's ITF. A decision that cites a counterexample, a nomos job that
derives its vectors and a binding that is checked against the model then
depend on three parsers of tool output that changes with every pin. One
typed family, read through one set of generated types, puts the parsing in
one place — the converters, each guarded by its vectors — and gives the
structural comparison of D-046 the canonical form it needs. Rivals
considered: adopting ITF as the trace format (it is untagged JSON that
protojson cannot read, and TLC and tlapm do not write it); keeping apme's
package, whose values are TLC's printed strings (no canonical form, so no
structural comparison and no reuse by Apalache traces); making nomos's
typed `HostingVector` the standard (binds every model to nomos's
vocabulary); one package for everything (a journal and a counterexample
have different writers and lifetimes, and a consumer of one should not
compile the other). What would overturn it: a tool whose output no
converter can bring into `Value`, which the `unserializable` value
records rather than hides.

## Consequences

- The run record of [[REQ-00020-write-the-record-of-a-run]] is
  `<name>.evidence.v0.RunRecord`; it carries at least what
  [[domain-model-judging]] requires of it, and apme's `CheckResult` fields
  map onto it.
- The manifest gains `project` on a check of kind `WITNESS`. The field
  tables of [[product-specification-model-directory]] and
  [[domain-model-bridge]] read with it; which tools and modes may carry it
  is settled with the schema in M2 and recorded in the tables of
  [[D-038-a-check-carries-exactly-the-options-of-its-tool-and-mode]].
- [[domain-model-glossary]] reads with the new terms Value, Trace,
  Provenance, Counterexample, RunRecord, Vector, Journal, Converter and
  Conformance vector; the M2 schema work writes their definitions beside the
  schemas.
- devbox-setup's `itf.proto` is the sample; its successor is the ITF
  converter of this repository.
- nomos records the other side of the bridge as NOM-FR-16 (Sources); this
  decision carries no obligation on nomos beyond the ownership split above.
- Trace validation of implementations stays outside the first product, as
  [[formal-verifier]] lists it; the `journal` schema is the one shaping
  constraint kept now.

## Sources

- The owner's decision, relayed in the owner's brief of 2026-11-10
  (Russian; rendered here in English): Q-D is accepted — one family of
  protobuf formats; the tools' native formats (TLC `-tool` and `-dumpTrace
  json`, ITF, TTrace, `-coverage`, the tlapm report) are converter inputs
  with conformance vectors "document → message", `itf.proto` as the sample;
  the packages `<name>.trace.v0`, `<name>.evidence.v0`, `<name>.vector.v0`
  and `<name>.journal.v0` with the messages listed above; nomos owns the
  Arche vocabulary, the projections and the membership check, bindings the
  journal emitter and the replay driver; apme converts thirty-four
  packages; nomos replaces the TLC call in `scripts/hosting_vectors.py`;
  trace and evidence in M2 and M3, vector in M3, journal as a schema in
  M2, `validate-trace` the next horizon.
- devbox-setup `7f519ea`, `roles/devbox/files/dot_ai/skills/tla-plus/proto/apalache/itf/v1/itf.proto`
  and `itf_vectors.txtpb` (file last changed at `52114eb`, 2026-10-20):
  `Trace`, `Meta`, `State`, `Value` with `bool`, `string`, `int64`,
  `bigint`, set, tuple, sequence, map, record and unserializable kinds;
  `ConformanceVectors` of `ItfCase {json, valid, parsed, note}`.
- apme `master` `b57c255`, `proto/apme/tlamodels/v1/counterexample.proto`
  and `results.proto` (`Results {tools, checks}`, `CheckResult {id, status,
  expect, observed, detail, violated, states_generated, distinct_states,
  depth}`).
- nomos `ae838bb` (branch `work_on_nomos_with_astra`, not pushed):
  `proto/nomos/hosting/v1/conformance.proto` (`HostingVector {name,
  situation, stimulus, observable_outcome, rationale, steps, claim_refs,
  provenance}`, `Step {event, observation}`, `ClaimReference {document,
  invariant}`, `Provenance {model, config, witness_module, witness_operator,
  sources, tool_sha256}`), `scripts/hosting_vectors.py:513-527` (`java …
  tla2tools.jar … -dumpTrace`),
  `requests/2026/11/08/formal-verifier/NOM-FR-16-model-code-conformance-both-ways.md`.
- H. Cirstea, M. A. Kuppe, B. Loillier, S. Merz, "Validating Traces of
  Distributed Programs Against TLA+ Specifications", arXiv:2404.16075,
  submitted 2024-04-24, abstract fetched 2026-11-10: traces record updates
  to specification variables and are validated by constrained model
  checking with TLC. CCF's trace validation under `tla/` of
  `microsoft/CCF`, named by the owner; not fetched.
- Apalache ADR-015 (ITF) and `tlaplus/tlaplus` issue #1467 (TLC's JSON
  trace loses type information), as read for
  [[product-specification-research]].
