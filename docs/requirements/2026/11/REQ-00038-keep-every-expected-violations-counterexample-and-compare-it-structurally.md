---
note_id: "20261110120000338"
created: 2026-11-10
language: en
type: note
subtype: requirement
retention: active
aliases:
  - "REQ-00038"
kind: functional
serves:
  - "[[formal-verifier#Mira the model author]]"
  - "[[formal-verifier#Otto the modelling agent]]"
status: accepted
supersedes:
  - "[[REQ-00021-keep-or-derive-counterexamples-by-declared-policy]]"
superseded_by: []
anchored_by:
  - "trace-schema"
  - "counterexample-schema"
  - "converter-vectors-schema"
  - "compare-rewrite-and-record-kept-counterexamples"
  - "kept-counterexample-matches-also-re-serialised"
  - "update-kept-rewrites-only-the-selected-checks"
  - "orphan-owned-as-a-finding-passes"
  - "orphan-deleted-after-repair-passes"
authorship: agent
assistant: claude-fable-5-1
---
# REQ-00038 — Keep every expected violation's counterexample, compare it structurally, and rewrite it only on request

## Need

A kept trace is the evidence a decision cites, and a witness's trace is
what shows that a holding check is not vacuous. The predecessor let each
model choose whether to keep traces at all and compared kept ones byte for
byte, so a derived witness could vanish without a red run and a tool
upgrade could rewrite every kept file
([[D-046-the-trace-of-every-expected-violation-is-kept-in-the-repository-and-written-only-by-the-tool]]).

## Requirement

For every check that expects a violation, a judged run compares the
counterexample it produced — the regression key and the trace, as
`<name>.evidence.v0` `Counterexample` defines them
([[D-047-one-protobuf-family-carries-traces-evidence-vectors-and-journals]])
— with the kept file `counterexamples/<check id>.json`, structurally, and
fails the check when the file is missing or differs; the update request
(`--update-kept`) rewrites the kept files of the selected checks whose
outcome matched and nothing else. A check expecting a holding outcome whose
run reports a violation fails, and the run writes that trace to
`counterexamples/<check id>.json`, which validation then reports as an
orphan until the author owns or removes it. A check expecting `HOLDS` whose
run distinguished no state fails.

## Acceptance

| Given | When | Then |
|---|---|---|
| contrast `counter.mutex.no-lock` and `counterexamples/counter.mutex.no-lock.json` whose key and canonical trace equal the run's | Mira runs the check | `pass`, kept comparison matched |
| the same file re-serialised with other whitespace and key order | Mira runs the check | `pass`: comparison is structural |
| the same, after a model change that lengthens the trace by one state | Mira runs the check | `fail`, reported as "kept counterexample differs", naming the trace length and the first differing state |
| the same, with `--update-kept` | Mira runs it | the file is rewritten from this run and the check passes; no other kept file changes |
| witness `counter.witness.both-waiting` with no kept file yet | Mira runs it | `fail`, reported as "no kept counterexample"; with `--update-kept` the file is written and the check passes |
| holding check `counter.mutex` after a change that breaks the lock | Mira runs `check '*'` | `counter.mutex` is `fail` and `counterexamples/counter.mutex.json` is written; the next `validate` reports that file as an orphan and `check` refuses to start |
| the same, after Mira changes `counter.mutex` to expect `MutualExclusion` violated with `kind: FINDING` and a `notes` reference | Mira validates and runs it | no finding; the check passes against the kept file |
| the same, after Mira repairs the lock and deletes the file instead | Mira validates and runs it | no finding; `counter.mutex` passes |
| a `HOLDS` check whose configuration admits no initial state | Mira runs it | `fail`, reported as "no state was distinguished"; TLC's own exit status was 0 |

## Anchors

- [[REQ-00021-keep-or-derive-counterexamples-by-declared-policy]] (predecessor)
- [[D-046-the-trace-of-every-expected-violation-is-kept-in-the-repository-and-written-only-by-the-tool]],
  [[D-039-a-missing-or-unowned-kept-counterexample-is-a-failure]],
  [[D-040-a-judged-run-starts-only-on-a-valid-model-and-runs-on-a-snapshot]]
- [[INV-00032-a-kept-counterexample-is-written-only-by-the-tool-on-request-or-on-an-unexpected-violation]],
  [[INV-00033-every-expected-violation-keeps-its-counterexample-and-no-policy-is-declared]],
  [[INV-00034-a-kept-counterexample-must-match-the-run-structurally-unless-it-is-rewritten]]
- Rules R23, R24 and R32 of [[product-specification-counterexample-rules]]
- apme `master` `8f3a049`,
  `internal/tlamodels/counterexample/counterexample.go:131-154` (a missing
  package reads "is not kept", a differing one "differs from this run").
- `tlaplus/tlaplus` issue #1475, fetched 2026-11-10 (exit 0 over an empty
  state space).
