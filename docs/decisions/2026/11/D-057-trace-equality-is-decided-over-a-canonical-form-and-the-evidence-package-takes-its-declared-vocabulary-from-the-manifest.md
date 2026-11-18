---
note_id: "20261118120000057"
created: 2026-11-18
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-057"
status: proposed
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-057: Trace equality is decided over a canonical form, and the evidence package takes its declared vocabulary from the manifest

## Decision

- `daidalos.trace.v0` carries `Value` as a oneof of the nine kinds
  [[D-047-one-protobuf-family-carries-traces-evidence-vectors-and-journals]]
  lists, with an integer in `int_value` inside int64 and in `big_int_value`
  (a decimal string) outside it, sequences and tuples as one kind, and
  `State {index, action, vars}` and `Trace {meta, param, variable, state,
  loop_to, stuttering}` with every variable in full.
- The canonical form of a value: sets sorted with duplicates removed;
  function entries sorted by key, a function over `1..n` becoming a
  sequence, a function over strings becoming a record, the empty record
  being the empty sequence; integers in the narrowest form; strings
  compared by code point. Values order by kind, then within the kind. The
  canonical form of a trace: every value canonical, variable names sorted,
  `index` set to the position from 1, `meta` and every action location
  cleared. Two traces are equal exactly when their canonical forms are
  equal as messages; a counterexample equals another when their regression
  keys and canonical traces are equal
  ([[INV-00034-a-kept-counterexample-must-match-the-run-structurally-unless-it-is-rewritten]]).
  Provenance, options and digests are not compared.
- A `*_sha256` is the SHA-256 over the RFC 8785 serialisation of the proto3
  JSON form; no schema has a floating-point field. A file a program writes
  has one stable layout: fields in field-number order, map keys sorted,
  two-space indent, one final newline; readers accept any layout
  ([[D-002-every-format-is-declared-in-protobuf]]).
- `daidalos.evidence.v0` imports `daidalos.model.v0` for `Tool`, `Mode`,
  `ModelStatus`, `ExpectedOutcome`, `SimulateOptions` and
  `ApalacheOptions`, so that the declared side of a record is the
  manifest's own vocabulary and cannot drift from it; `OutcomeClass`, the
  observed union, adds `UNREAD` and `ERROR` to the declared classes. A kept
  file written for an unexpected violation carries the `holding` outcome
  that was declared, and gains a kind only when the update request rewrites
  it ([[D-046-the-trace-of-every-expected-violation-is-kept-in-the-repository-and-written-only-by-the-tool]]).
- `RunRecord` records the model's status once per run and every selected
  check in id order; `CheckResult` carries tool, mode, the declared and
  observed outcomes, verdict, counts, timing and the kept-file comparison;
  apme's `Results` and `CounterexamplePackage` map onto them field by field
  (the mapping is in the schema comments).
- `daidalos.journal.v0` is newline-delimited JSON: line one a
  `JournalHeader`, then one `Event` per line with a clock of process,
  Lamport counter and wall time. It has no writer in the first product.

## Rationale

Equality over a canonical form is what lets a kept counterexample survive
a re-serialisation, a change of key order or a different converter's
spelling of the same value, which SC-00017 requires, while a byte
comparison would fail on all three. Clearing action locations keeps a kept
file valid when an unrelated edit moves line numbers, as apme's packages,
which hold action names only, already assume. Importing the manifest's
enums ended two drifts the first draft had (`MODE_TRANSLATION` against
`MODE_TRANSLATION_CURRENT`, different tool numbering). Rivals considered:
comparing action locations (a brittle kept file); a self-contained evidence
package (readers need one schema fewer, but the converters in Go would
translate between two copies of one vocabulary). What would overturn it: a
consumer that must read records without the manifest schema.

## Consequences

- [[WS-00017-outcome-readers-and-trace-converters]] implements `canon` and
  the digest exactly as the `trace.proto` header states them, and adds the
  committed tests over the examples that
  [[SC-00016-a-trace-value-outside-int64-keeps-its-value]] and
  [[SC-00017-a-re-serialised-counterexample-reads-as-the-same-message]]
  describe; [[WS-00019-kept-counterexamples]] replaces the illustrative
  kept example with the file the judge writes for the template's contrast.
- `RunOptions.check_deadlock` records the deadlock setting in effect for
  TLC, whose setting lives in the configuration
  ([[D-033-a-tlc-checks-deadlock-setting-lives-in-its-configuration]]).
- `journal.proto` carries no code anchor until a requirement for
  `validate-trace` exists.

## Sources

- The executing agent's runs of 2026-11-17 and 2026-11-18: `buf lint`,
  `buf format -d` and `go build` clean over all nine packages; a strict
  protojson reader reads all six examples and refuses an unknown field; the
  bigint values `18446744073709551616` and `-9223372036854775809`
  round-trip equal through wire and JSON; the kept example and its
  re-serialised copy (13303 against 8999 bytes) are equal under
  `proto.Equal`; the trace digest recomputes to
  `59d8bd160a4994f749294e7a21928785bacc1bb1aa8201ef52f2ac9201231aba`.
- apme `base/proto/apme/tlamodels/v1/{counterexample,results}.proto`, the
  devbox `itf.proto` sample and nomos's `HostingVector`, read 2026-11-17 as
  the inputs of the mapping.
