---
note_id: "20261120090000064"
created: 2026-11-20
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-064"
status: proposed
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-064: A vector unrolls a lasso once, and converters are pinned by vector sets read through a conformance package

## Decision

- `daidalos.vector.v0.Vector` carries the fields of
  [[D-047-one-protobuf-family-carries-traces-evidence-vectors-and-journals]]
  typed with `trace.v0.Value` and `evidence.v0.Provenance`, plus
  `schema_version`. A lasso trace is unrolled once: after the steps for
  states 2 to n, one more step repeats the event and observation of the
  state `loop_to` names (or of state n when the trace stutters), so the
  last observation equals the one the cycle returns to; the vector has no
  loop field. `situation` is the first state's value of
  `observation_var`; `hide` documents what the author left unobserved and
  no other variable enters a vector.
- The converter conformance vectors live in `vectors/<converter>.txtpb`,
  one text-protobuf file per converter, read strictly as
  `daidalos.conformance.v0.VectorSet`. A `ConverterVector` names its
  documents by path (a capture of
  [[WS-00015-fixtures-captured-from-the-pinned-builds]], or a constructed
  document that names the capture it was derived from and the edit), the
  run's facts the reader needs (entrypoint, arguments, exit, deadline), and
  one expectation: `converted` (an `evidence.v0.ObservedOutcome` and/or a
  `trace.v0.Trace`, compared with `proto.Equal`), `refused` (the converter
  fails and yields nothing) or `absent` (no document to convert). Expected
  traces are in the written canonical form of
  [[D-057-trace-equality-is-decided-over-a-canonical-form-and-the-evidence-package-takes-its-declared-vocabulary-from-the-manifest]],
  locations and meta kept.
- Six converters are pinned: TLC `-tool` output, TLC `-dumpTrace json`,
  TLC TTrace module, Apalache ITF, Apalache report and tlapm report. The
  Apalache report is added to D-047's list because the readings of
  [[D-063-the-outcome-readers-follow-the-captured-behaviour-of-the-pinned-builds-where-it-differs-from-the-analysis]]
  for temporal violations and `ExecutionsTooShort` live there. Each set's
  header states the reading rules its vectors pin: the TLC body of the
  first severity-1 message, the first Apalache E-level entry, tlapm's
  `[ERROR]:` entry; an Apalache property is named only when the option the
  report's index refers to lists exactly one
  ([[REQ-00031-check-with-apalache-naming-a-violation-only-when-the-report-identifies-it]]).
- The kept counterexample of a TLC check is converted from the `-tool`
  output, which types model values, sets and functions; the JSON dump reads
  values with JSON's own types and is a second source, not the one the
  judge keeps. The ITF converter is literal: it keeps Apalache's auxiliary
  temporal variables and sets `loop_to` only from ADR-015's `loop`, which
  the pinned Apalache does not write.
- [[D-062-the-run-record-keeps-state-counts-for-multi-worker-checks-omits-depth-and-the-judge-pins-tlcs-fingerprint]]
  is applied inside the TLC reader: `depth` is omitted with more than one
  worker, and a violating simulation yields no counts.

## Rationale

Unrolling the loop once keeps a vector a plain sequence of steps, which is
what nomos's consumers read, while still showing the return; a loop field
can be added later without a breaking change. Naming documents by path
rather than copying their text keeps one copy of every capture and lets
the capture program's drift check cover the vectors. Rivals considered: a
`loop_to` on the vector (every consumer would have to handle it now);
vectors with inlined documents (two copies of each capture); converting
kept counterexamples from the JSON dump (loses value types). What would
overturn it: a consumer that needs the loop marked explicitly, or an
Apalache release that writes `loop`.

## Consequences

- [[WS-00017-outcome-readers-and-trace-converters]] implements the six
  converters against the 72 vectors (59 on captures, 13 constructed) and
  carries the `tests` anchor of
  [[SC-00016-a-trace-value-outside-int64-keeps-its-value]] on the test that
  runs them.
- No capture holds a genuine cycle under a violated liveness property, so
  the TLC `-tool` and TTrace sets have no back-edge vector; a fixture with
  one is to be added to the capture program before such a vector is
  written, rather than guessing TLC's text.
- A stuttering trace and a `loop_to` equal to the last index describe one
  behaviour but are distinct canonical forms; the converters always choose
  `stuttering` for a self-edge.

## Sources

- The executing agent's runs of 2026-11-19 and 2026-11-20: `buf lint`,
  `buf format -d --exit-code` and `txtpbfmt -dry_run` clean; a strict
  reader over all six sets and both vector examples reporting "all vector
  sets and examples read strictly; no problem", with six big integers
  outside int64 in canonical form and unknown keys refused; each `-tool`
  trace cross-checked against the JSON dump of the same run across 7 runs,
  and each TTrace against the plain output across 3 runs, all equal.
- devbox-setup `itf.proto` and `itf_vectors.txtpb`, nomos
  `nomos/hosting/v1/conformance.proto`, Apalache ADR-015, read 2026-11-19.
