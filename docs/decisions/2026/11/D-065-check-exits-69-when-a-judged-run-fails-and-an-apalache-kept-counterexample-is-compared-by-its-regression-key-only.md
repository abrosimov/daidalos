---
note_id: "20261120150000065"
created: 2026-11-20
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-065"
status: proposed
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-065: `check` exits 69 when a judged run fails, and an Apalache kept counterexample is compared by its regression key only

## Decision

- The exit-code table of
  [[D-055-the-entrypoints-exit-codes-are-64-usage-65-pin-mismatch-and-66-run-failed]]
  gains 69, `judged run failed`: at least one selected check is not `pass`,
  or a pattern selects no check
  ([[INV-00002-a-judged-run-passes-only-when-every-selected-check-passes]]).
  A failed run writes its record before exiting; a pattern that selects
  nothing exits before anything runs. Validation findings exit 67 and run
  nothing ([[D-040-a-judged-run-starts-only-on-a-valid-model-and-runs-on-a-snapshot]]).
- The verdict follows rule R9 and
  [[INV-00001-a-check-passes-only-on-its-declared-outcome-and-property]]
  with these reasons: `outcome matches`; `no state was distinguished` for a
  `HOLDS` with zero distinct states (rule R32 of
  [[product-specification-counterexample-rules]]); `expected a violation of
  X; none occurred`; `expected C of X; observed C naming A and B`; `expected
  HOLDS; observed INVARIANT_VIOLATED of one of A and B, which the report
  does not name` for an Apalache check listing several invariants
  ([[SC-00031-a-violation-among-two-listed-invariants-is-not-named]]);
  `expected D; observed CLASS` otherwise, the tool's message kept in the
  observed outcome; a reached deadline gives `inconclusive` with `the
  check's deadline of N s stopped the tool`, and at the deadline the tool's
  process group is killed at once.
- Every judged TLC run carries `-fp 1 -seed 1`
  ([[D-062-the-run-record-keeps-state-counts-for-multi-worker-checks-omits-depth-and-the-judge-pins-tlcs-fingerprint]]),
  a simulation's declared seed replacing `-seed`; `-tool` and `-dumpTrace
  json` give the reader its documents; each Apalache check gets its own
  `--out-dir`, so exactly one trace belongs to the run.
- The run record lists the identities of the tools whose checks ran, the
  model's status once, every check in id order with its declared and
  observed outcome, verdict and reason, the counts of D-062, and the
  digest of the produced trace for TLC checks only. It has no durations and
  no run-dependent path, so two runs of the same inputs are byte-identical
  ([[INV-00018-two-judged-runs-give-byte-identical-records]],
  [[SC-00034-two-judged-runs-of-the-template-give-identical-records]]).
- The pinned Apalache `check` returns a different counterexample on
  identical inputs (three runs of the template's contrast gave three
  five-state traces differing in states 3 and 4), while its class, the
  named property and the trace length were stable. Therefore
  [[WS-00019-kept-counterexamples]] compares an Apalache kept
  counterexample by its regression key (observed class, named properties,
  trace length) and keeps its trace without comparing it; the structural
  comparison of
  [[INV-00034-a-kept-counterexample-must-match-the-run-structurally-unless-it-is-rewritten]]
  applies in full to TLC counterexamples, whose traces are reproducible
  with one worker. This extends the finding of
  [[D-058-the-templates-apalache-checks-run-through-an-entry-module-and-no-apalache-simulate-check-enters-the-template]]
  from `simulate` to `check`.
- `unestablished_construct` lists, when every check is selected, the
  constructs no passing holding check names.

## Rationale

69 is the next free code after 68. Killing the group at the deadline
without a grace period is the only way a tool that ignores `SIGTERM` cannot
hang a run; the deadline alone sets `timed_out`
([[D-063-the-outcome-readers-follow-the-captured-behaviour-of-the-pinned-builds-where-it-differs-from-the-analysis]]).
A digest of a trace that changes on every run would break byte identity
for no gain; comparing the regression key still catches a violation that
disappears, changes class or names another property. Rivals considered: a
grace period before `SIGKILL` (a hung tool holds the run); comparing
Apalache traces structurally (fails at random); dropping Apalache
counterexamples from the kept files (loses the trace a reader wants to
see). What would overturn it: an Apalache release whose symbolic search
is deterministic on identical inputs.

## Consequences

- [[SC-00032-an-unproved-step-fails-the-judged-proof-check]],
  [[SC-00033-a-contrast-whose-violation-disappears-fails]], SC-00034,
  [[SC-00035-a-holds-check-over-no-state-fails]] and SC-00031 pass against
  the image; INV-00001, INV-00002,
  [[INV-00016-held-checks-run-and-are-judged-as-active-ones]] and INV-00018
  carry tests anchored on their statements and move to `checked`.
- The template's eleven checks all pass under the judge in about 70 s per
  run under emulation.
- A test that a stray Apalache configuration file in the model directory
  does not change a judged outcome
  ([[INV-00020-no-run-reads-outside-the-mount-and-the-image]]) waits for
  the file name the pinned Apalache reads to be confirmed.
- A tool message about a file in a source dependency keeps the snapshot's
  path; the template has no source dependency.

## Sources

- The executing agent's runs of 2026-11-20: `go test ./...` and
  `golangci-lint run` with and without the `image` tag clean; `task
  image:test IMAGE=daidalos:ws-00018` with 48 image tests (63 with
  subtests) passing in 282 s; the template's `check '*'` passing in 70 s
  and twice giving a 6823-byte record identical byte for byte once the
  Apalache digest was left out; three manual runs of
  `counter.apalache.mutex.no-lock` giving three different five-state ITF
  traces with the same class, property and length.
