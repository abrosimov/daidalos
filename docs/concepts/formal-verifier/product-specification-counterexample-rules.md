---
note_id: "20261110120000008"
created: 2026-11-10
language: en
type: note
subtype: concept-detail
retention: active
concept: "[[formal-verifier]]"
status: wip
authorship: agent
assistant: claude-fable-5-1
source_refs:
  - "the owner's brief of 2026-11-10 (decision Q-B, recorded as D-046)"
  - "abrosimov/apme master b57c255, proto/apme/tlamodels/v1/counterexample.proto; master 8f3a049, AGENTS.md, tla-models/README.md"
  - "tlaplus/tlaplus issue #1475, fetched 2026-11-10"
fpf_patterns: []
---
# Product specification — the rules for keeping counterexamples

This facet replaces the section "How counterexamples are kept" of
[[product-specification-model-rules]] — rules R23 and R24 and the table of
options — under
[[D-046-the-trace-of-every-expected-violation-is-kept-in-the-repository-and-written-only-by-the-tool]]
(**Agreed**). Rules keep their ids; R32 is new. As in the facet it amends,
a rule marked **checked** is part of validation
([[REQ-00017-validate-a-model-directory]]) or of a judged run
([[REQ-00038-keep-every-expected-violations-counterexample-and-compare-it-structurally]]).

## How counterexamples are kept

**Agreed** (D-046): there is no per-model policy and no option table. The
options of apme's OQ-00032 are not decided here for apme; this standard
simply keeps every expected violation's trace.

- **R23 — every check that expects a violation keeps its counterexample**,
  whatever its kind (contrast, finding, witness, probe), as one file
  `counterexamples/<check id>.json` in the `Counterexample` form of
  `<name>.evidence.v0`
  ([[D-047-one-protobuf-family-carries-traces-evidence-vectors-and-journals]]):
  the regression key — observed class, violated property names, state
  counts, trace length — and the trace with structural values in canonical
  form. The manifest declares nothing about it. **checked**: a passing
  violation needs its file; a missing one fails the check
  ([[D-039-a-missing-or-unowned-kept-counterexample-is-a-failure]]).
- **R24 — a kept counterexample is written only by the tool, never by
  hand**: on the update request (`--update-kept`) from a run of that check
  whose outcome matched, or for an unexpected violation of a check that
  expects a holding outcome, which fails the run. Every judged run compares
  the produced counterexample with the kept one structurally — equal
  regression keys, equal canonical traces — and fails the check on a
  difference, naming the key field or the first differing state.
  **checked** by comparison on every judged run; a file under
  `counterexamples/` that no check expecting a violation owns is a
  validation finding (D-039), and no judged run starts while one exists
  ([[D-040-a-judged-run-starts-only-on-a-valid-model-and-runs-on-a-snapshot]]).
- **R32 — a check that expects `HOLDS` and distinguished no state is not a
  pass.** TLC exits 0 and reports no error over an empty state space; a
  `HOLDS` over no states checked nothing. **checked** in a judged run: the
  verdict is `fail`, with the reason that no state was distinguished.
- **R11** (a counterexample of a contrast or a finding lands in a commit of
  its own before the change that answers it) stays guidance, as
  [[product-specification-model-rules]] states it.

## What an unexpected violation leaves behind

A holding check that is violated fails its run, and the tool writes the
trace to `counterexamples/<check id>.json` (R24). That file belongs to no
check expecting a violation, so validation reports it as an orphan and
`check` refuses to start. The author has two ways out, and the tool takes
neither for them:

1. the check becomes an expected violation of `kind: FINDING`, with a
   reference in its `notes` to the problem card or discovery note that
   records what was found; the file is then owned and compared like any
   other;
2. the model is repaired and the author deletes the file.

## Why structural comparison

Byte comparison (apme's practice) rewrites every kept file when a tool
upgrade reprints a value; keeping nothing (nomos's practice for its model
gate) lets a witness disappear silently. Comparing the regression key and
the canonical trace keeps the evidence in the repository and makes a
difference mean a change of the counterexample, not of its printing. The
preference the predecessor section stated for a record-and-digest option is
withdrawn: a digest shows that something changed, the kept trace shows
what.

## Evidence

- The owner's brief of 2026-11-10, as recorded in D-046.
- apme `master` `b57c255`, `proto/apme/tlamodels/v1/counterexample.proto`
  (the package form this standard's `Counterexample` is a superset of);
  apme `8f3a049`, `AGENTS.md` ("only `--update-packages` rewrites one"),
  `tla-models/README.md` (witnesses and probes derived today).
- `tlaplus/tlaplus` issue #1475, <https://github.com/tlaplus/tlaplus/issues/1475>,
  fetched 2026-11-10: exit 0 and "No error has been found" over an empty
  state space (opened 2026-10-14; maintainer's reply of 2026-10-15 quoted in
  D-046).
