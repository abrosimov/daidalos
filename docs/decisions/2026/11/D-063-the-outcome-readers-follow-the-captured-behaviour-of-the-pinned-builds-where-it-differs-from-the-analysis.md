---
note_id: "20261119170000063"
created: 2026-11-19
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-063"
status: proposed
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-063: The outcome readers follow the captured behaviour of the pinned builds where it differs from the analysis

## Decision

The fixtures of [[WS-00015-fixtures-captured-from-the-pinned-builds]]
(`fixtures/index.md`, 54 fixtures, 101 runs of the pinned builds) confirm
32 of the messages [[domain-analysis-verifier-behaviour]] quotes and show
12 that differ. The readers of
[[WS-00017-outcome-readers-and-trace-converters]] follow the captures,
which are rerun on every pin change, and read as follows where the
analysis differs:

- **TLC names a violated assumption by its location**, `Assumption line L,
  col C to line L', col C' of module M is false.`, not by its name. The
  reader maps the location to the named `ASSUME` through the module text
  the validation already scans; a location that matches no named `ASSUME`
  leaves the property unnamed, and the check fails under
  [[INV-00006-a-violated-property-is-named-only-from-the-tools-report]].
- **TLC under `-continue`** prints violations and exits 0 with `No error
  has been found.`; a violation message with exit 0 is read as `UNREAD`
  (the report and the status disagree). `-continue` is not an option of a
  judged check ([[D-038-a-check-carries-exactly-the-options-of-its-tool-and-mode]]).
- **TLC evaluation failures** exit 75 for the initial predicate, the next
  state relation and an invariant failing in the initial state, 76 only
  for an invariant failing later, 255 (`TLC threw an unexpected
  exception.`) for a liveness evaluation failure and 10 for a
  postcondition evaluation failure; the reader classes `ERROR` from the
  message, never from the code alone.
- **`Temporal properties X and Y were violated.`** appears only when the
  configuration lists the properties in one order; in the other TLC names
  one of them. The reader reads whatever names appear, and
  [[INV-00005-an-expected-violation-is-identifiable-from-the-tools-report]]
  stays as written.
- **SANY exits 255 on a syntax error** with or without `-error-codes`, and
  4 on a semantic error with it (0 without); the reader classes by exit
  status and `***Parse Error***` or `Semantic errors:`
  ([[SC-00050-a-sany-parse-error-exits-with-sanys-own-non-zero-status-in-pass-through]]).
- **The pinned translator writes no checksum** into the `BEGIN TRANSLATION`
  line; staleness is read only by comparing the retranslated module with
  the committed one
  ([[INV-00019-a-committed-pluscal-translation-regenerates-unchanged]]). A
  stale translation has no class of its own in
  [[D-028-the-expected-outcome-vocabulary-read-from-exit-code-and-report]]
  and is read as a failure of the `CURRENT` outcome.
- **Apalache parse errors exit 255**, not 150, with `Parsing error:`; a
  missing type annotation exits 255, not 120; choosing from an infinite
  set exits 255, not 75. The reader classes `ERROR` by message.
- **An Apalache temporal violation is printed as `state invariant 0
  violated.`**; the reader takes `PROPERTY_VIOLATED` from the check's
  `temporal` option together with the `Found N temporal properties` line,
  and `INVARIANT_VIOLATED` otherwise.
- **Apalache under `--no-deadlock` with `--discard-disabled=true`** exits 0
  with `The outcome is: ExecutionsTooShort`; the reader reads it as
  `HOLDS` and keeps the outcome string in the record's message.
- **tlapm without `--strict` exits 3** on a failed obligation, not 0; with
  `--strict`, 10, 11 and 12 are confirmed; 3 is also a parse error and a
  stop by signal (`Unix.EINTR`). The judge takes `timed_out` from its own
  deadline, never from a tool's exit code, and tlapm has `--cache-dir` and
  `TLAPM_CACHE_DIR`, so the judged run may move `.tlacache` under
  `.build/` (the pass-through exception of
  [[D-029-pass-through-adds-a-fixed-documented-set-of-defaults]] stands).
- **TLC writes no `-dumpTrace` file on an assertion failure**; the reader
  takes the assertion class from the message and expects no trace.
- The mutation suite (a violation removed, a property renamed, a second
  property violated, a timeout) is read as the index records: every
  mutation yields an observed outcome that differs from its declaration
  and must be judged `fail`, the timeout `inconclusive`.

## Rationale

The owner ordered fixtures before the judge
([[D-049-the-first-product-is-delivered-in-four-stages-with-spikes-beside-them]])
because the messages the analysis quotes come from source, not from runs;
the captures are now the evidence, and a reader written to the analysis
would misread an assumption violation, a syntax error and every Apalache
parse error. Rivals considered: amending the analysis facet first (its
body is landed and immutable; a successor facet can follow, citing the
index); reading classes from exit codes alone (the codes overlap, as the
75/76/255/10 spread shows). What would overturn it: a pin change whose
rerun of the fixtures changes a message, which the capture program reports
as a problem.

## Consequences

- WS-00017 tests every reader against every fixture and the mutation
  suite; `go run ./fixtures/capture run` reruns the captures on a pin
  change and fails on any drift (risk R2 of [[domain-analysis]]).
- [[SC-00030-every-tool-and-outcome-has-a-fixture-captured-from-the-pinned-build]]
  passes with three exceptions recorded in the index: TLC 152 and 153,
  the JVM's exit 1 and a genuine tlapm internal error are not reproducible
  in a small model; Apalache's reading of `.apalache.json` leaves no trace
  in its output.
- A successor to [[domain-analysis-verifier-behaviour]] may be written,
  citing `fixtures/index.md`; until then the index is the authority on the
  pinned builds.

## Sources

- `fixtures/index.md` and `fixtures/comparison.json` of 2026-11-19, written
  by `fixtures/capture` from the captures against image
  `sha256:90846c57…` (tla2tools `2026.11.15.002146`, Apalache `0.62.4`,
  tlapm `bf665f4`); the final capture of all 54 fixtures took 488 s and
  reported no problem.
- The captures named in the index for each row above, among them
  `tlc-assumption-violated/plain`, `mutation-second-property-tlc-continue`,
  `tlc-evaluation-failure/{init,next,invariant-later,liveness-initial,postcondition}`,
  `sany-syntax-error/{plain,raw-no-error-codes}`, `pcal-current/plain`,
  `apalache-parse-error/{syntax,semantic}`,
  `apalache-property-violated/temporal`, `apalache-no-deadlock/plain`,
  `tlapm-obligation-failed/raw-no-strict`, `tlapm-timeout/plain`,
  `tlc-assertion-violated/tool`.
