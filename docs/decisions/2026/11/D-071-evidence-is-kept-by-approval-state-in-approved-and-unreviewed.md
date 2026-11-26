---
note_id: "20261126100000071"
created: 2026-11-26
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-071"
status: accepted
supersedes:
  - "[[D-046-the-trace-of-every-expected-violation-is-kept-in-the-repository-and-written-only-by-the-tool]]"
  - "[[D-047-one-protobuf-family-carries-traces-evidence-vectors-and-journals]]"
superseded_by: []
authorship: agent
assistant: claude-opus-5-5
---
# D-071: Evidence is kept by approval state, in `approved/` and `unreviewed/`, and one protobuf family carries it

## Decision

### Kept evidence

- There is no per-model counterexample policy. The manifest has no
  `counterexamples` field, and the four options of D-021 (kept byte for
  byte, kept canonical, record and digest, derived) are withdrawn for this
  standard. apme's open question OQ-00032 stays apme's.
- A unit keeps its evidence in two directories, by approval state, and
  commits both:

| File | Message | Written | Compared |
|---|---|---|---|
| `approved/<check id>.counter-example.json` | `daidalos.evidence.v0.Counterexample` | only by `check --update-kept`, from a run of that check whose outcome matched | structurally, on every run |
| `approved/<check id>.scenario.json` | `daidalos.vector.v0.Vector` | with the counter-example, by `--update-kept` | on every run |
| `unreviewed/<check id>.counter-example.json` | `daidalos.evidence.v0.Counterexample` | by the tool, automatically, when a check that should hold is violated | — |

- Every check that expects a violation — a contrast, a finding, a witness
  or a probe alike — has an approved counter-example. It carries the
  **regression key** — the observed class, the names of the violated
  properties, the state counts as the tool reports them, and the length of
  the trace — and the **trace**, with structural values in their canonical
  form.
- Comparison is structural, never byte for byte: the approved and the
  produced counter-example are equal when their regression keys are equal
  and the canonical forms of their traces are equal. A difference fails the
  check, and the record names the key field or the first state that
  differs. An Apalache counter-example is compared by its regression key
  only
  ([[D-065-check-exits-69-when-a-judged-run-fails-and-an-apalache-kept-counterexample-is-compared-by-its-regression-key-only]]).
- The approved scenario is the trace an implementation is tested against,
  for a check that declares `project`. It is projected from the approved
  counter-example, not from the latest run, and carries the digest of that
  counter-example. Its commit is its publication: a consumer pins a commit
  and the file's digest.
- When a check expecting a holding outcome is violated, the run fails and
  the tool writes the trace to `unreviewed/<check id>.counter-example.json`,
  so that the evidence is not lost. While that file exists, no judged run
  starts. The author takes one of two ways: declares the check an expected
  violation of `kind: FINDING`, with a reference in its `notes` to the
  problem card or discovery note that records it, and runs
  `--update-kept`, which moves the file to `approved/`; or repairs the
  model and deletes the file. The tool never deletes it.
- Nothing but the tool writes under `approved/` or `unreviewed/`, and only
  in the cases above.
- A check that expects `HOLDS` and whose run distinguished no state is not
  a pass: its verdict is `fail`, with the reason that no state was
  distinguished.
- A violation runs with one worker
  ([[D-038-a-check-carries-exactly-the-options-of-its-tool-and-mode]]), so
  the trace length of the regression key is defined.
- Rule R11 of [[product-specification-model-rules]] — the counterexample of
  a contrast or a finding lands in a commit of its own before the change
  that answers it — stays guidance.
- [[D-039-a-missing-or-unowned-kept-counterexample-is-a-failure]] stands
  for `approved/`: a missing approved counter-example fails its check; a
  file there that no check expecting a violation owns is a validation
  finding; the tool never deletes a kept file.

### The protobuf family

daidalos owns four protobuf packages, every one with the suffix `v0` and
every one declared as
[[D-069-every-format-is-declared-in-protobuf-and-a-file-whose-comments-must-survive-is-jwcc]]
requires. Their consumers are apme, nomos and the bindings of nomos's
designs. Field spellings are the engineers'; the content below is what each
package must carry.

| Package | Messages | What it is |
|---|---|---|
| `daidalos.trace.v0` | `Value` — one of bool, int (with a bigint form outside int64), string, model value, set, sequence or tuple, record, function, unserializable; a canonical form over which equality is decided, and a sha256 over the canonical JSON. `State {index, action {name, location, params}, vars}`, every variable in full, no diff against the previous state. `Trace {meta, params, vars, states, loop_to, stuttering}`. | the one trace form every tool's output converts into |
| `daidalos.evidence.v0` | `Provenance {model, check id, config, module, sources[] {path, sha256}, tool {name, version, sha256, banner}, image, platform}`. `Counterexample {revision, provenance, kind, claim, options, violated[], counts, trace, native {format, sha256}}` — a superset of apme's `apme.tlamodels.v1.CounterexamplePackage`; the kept file above. `RunRecord` — a superset of apme's `results.proto`; the record of [[REQ-00020-write-the-record-of-a-run]] and the Published Language of Judging in [[D-035-the-first-products-domain-is-four-bounded-contexts]]. | what a judged run leaves behind |
| `daidalos.vector.v0` | `Vector {name, situation: Value, stimulus, steps[] {event: Value, observation: Value}, observable_outcome, rationale, claim_refs[] {document, invariant}, provenance}` — nomos's `nomos.hosting.v1.HostingVector` generalised, without the Arche vocabulary. | the approved scenario above |
| `daidalos.journal.v0` | `Journal {provenance {binding, commit, run id}, events[] {seq, clock, action {name, params}, updates: map<string, Value>, correlation {request_id, correlation_id, causation_id, trace_id, span_id, attributes}}}`. | the trace of an implementation, for validation against the model |

- A counter-example carries the schema `revision` it was written under and
  a `native` entry: the native format it was converted from and the sha256
  of the native document. The native bytes stay in `.daidalos/`.
- A scenario is projected for a witness check that declares
  `project {event_var, observation_var, hide[]}`: the variable whose value
  is each step's event, the variable whose value is each step's
  observation, and the variables left out.
- A journal is laid out as the trace-validation work of Cirstea, Kuppe,
  Loillier and Merz and of CCF lays out its traces — one event per line
  with a clock, the updates to specification variables and the event — so
  that a later `validate-trace` command, through a TraceSpec module, reads
  it without re-layout. The vocabulary of events is nomos's.
- The tools' native formats are inputs of converters into these messages,
  never formats a consumer reads: TLC's `-tool` output and its
  `-dumpTrace json`, Apalache's ITF and its report, TLC's `*_TTrace_*.tla`,
  TLC's `-coverage` report and tlapm's report. Each converter ships
  conformance vectors "document → message"; a new tool pin that breaks a
  vector is caught before it corrupts a record.
- Ownership. daidalos owns the four packages and the converters. nomos owns
  the Arche vocabulary (`EventKind`, `Observation`, the OTel attributes,
  the telemetry receipt), the projection from `Vector` to
  `nomos.hosting.v1` and the membership check of a vector against its
  model. A binding owns the journal emitter and the replay driver.
- Migration, in the migration horizon of the first product: apme converts
  its thirty-four packages into `Counterexample`, and its forty-eight
  witnesses and seven probes gain approved counter-examples then; nomos
  replaces the TLC call of `scripts/hosting_vectors.py` with daidalos's
  `check` on a model whose witness checks declare `project`.
- Stages ([[D-049-the-first-product-is-delivered-in-four-stages-with-spikes-beside-them]]):
  the `trace` and `evidence` schemas are fixed in M2 and written by the
  judge in M3; the scenario is an option of a witness check in M3;
  `journal` is fixed as a schema in M2 and has no writer in the first
  product; `validate-trace` is the next horizon.

## Consequences

- [[D-046-the-trace-of-every-expected-violation-is-kept-in-the-repository-and-written-only-by-the-tool]]
  is superseded: its single directory `counterexamples/` is split by
  approval state, and the trace of an unexpected violation is an unreviewed
  file that blocks judged runs rather than an orphan; every other rule of
  it is restated above.
- [[D-047-one-protobuf-family-carries-traces-evidence-vectors-and-journals]]
  is superseded: a vector is no longer written from the latest run but
  projected from the approved counter-example into `approved/`, and the
  counter-example gains `revision` and `native`; every other point of it is
  restated above, with `daidalos` for `<name>`
  ([[D-050-the-repository-is-called-daidalos]]).
- [[REQ-00038-keep-every-expected-violations-counterexample-and-compare-it-structurally]],
  [[INV-00032-a-kept-counterexample-is-written-only-by-the-tool-on-request-or-on-an-unexpected-violation]],
  [[INV-00033-every-expected-violation-keeps-its-counterexample-and-no-policy-is-declared]],
  [[INV-00034-a-kept-counterexample-must-match-the-run-structurally-unless-it-is-rewritten]]
  and [[INV-00011-a-judged-run-writes-only-under-the-scratch-directory]]
  keep their landed bodies: `counterexamples/<check id>.json` reads
  `approved/<check id>.counter-example.json` for a check that expects a
  violation and `unreviewed/<check id>.counter-example.json` for one that
  does not, and the orphan of an unexpected violation reads as an
  unreviewed file that blocks judged runs.
- [[SC-00039-a-witness-check-that-declares-a-projection-writes-a-vector]]
  reads with the scenario written to `approved/<check id>.scenario.json`
  by `--update-kept`, not under `.build/` by every run.
- Rule R5 of [[product-specification-model-rules]] reads with the files
  under `approved/` and `unreviewed/` as the generated files that are
  committed.
- [[product-specification-counterexample-rules]] and
  [[domain-model-kept-counterexample]] are amended in place to the two
  directories.

## Evidence

- The owner's decisions of 2026-11-22 to 2026-11-26 (Russian; rendered
  here in English): evidence is kept by approval state, preserving D-046's
  guarantee that nothing is lost; `approved/<check id>.counter-example.json`
  is written only by `check --update-kept` from a run whose outcome matched
  and compared structurally on every run as D-046 and D-065 define;
  `approved/<check id>.scenario.json` is the approved trace an
  implementation is tested against, projected from the approved
  counter-example and not from the latest run, carrying that
  counter-example's digest, written with it by `--update-kept`, compared
  on every run and committed, the commit being the publication, consumers
  pinning a commit and the file digest;
  `unreviewed/<check id>.counter-example.json` is the trace of an
  unexpected violation, written automatically, committed, blocking every
  judged run until the author declares the check an expected violation of
  kind `FINDING` and runs `--update-kept` (the file moves to `approved/`)
  or repairs the model and deletes the file, the tool never deleting; the
  counterexample envelope gains a schema `revision` and a `native` entry
  with the native format and the sha256 of the native document, the bytes
  staying in scratch; this supersedes D-046, whose still-valid rules are
  restated, and the part of D-047 that puts vectors under `.build/`.
- For the points restated unchanged, the sources D-046 and D-047 cite, as
  read for those decisions and not re-read for this one: `tlaplus/tlaplus`
  issue #1475, <https://github.com/tlaplus/tlaplus/issues/1475> (TLC exits
  0 over an empty state space); apme `master` `b57c255`,
  `proto/apme/tlamodels/v1/counterexample.proto` and `results.proto`;
  nomos `ae838bb`, `proto/nomos/hosting/v1/conformance.proto`;
  devbox-setup `7f519ea`, `itf.proto` and `itf_vectors.txtpb`; H. Cirstea,
  M. A. Kuppe, B. Loillier, S. Merz, "Validating Traces of Distributed
  Programs Against TLA+ Specifications", arXiv:2404.16075.
