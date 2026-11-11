---
note_id: "20261110120000007"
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
  - "the owner's brief of 2026-11-10 (decision Q-B, recorded as D-046; decision Q-D, recorded as D-047)"
  - "the domain model of formal-verifier, domain-model-judging.md (2026-10-31)"
  - "abrosimov/apme master b57c255, proto/apme/tlamodels/v1/counterexample.proto, master 8f3a049, internal/tlamodels/check/run.go, internal/tlamodels/counterexample/counterexample.go"
fpf_patterns: []
---
# Domain model — the KeptCounterexample aggregate

This facet of [[domain-model]] replaces the section "Aggregate:
KeptCounterexample" of [[domain-model-judging]] under
[[D-046-the-trace-of-every-expected-violation-is-kept-in-the-repository-and-written-only-by-the-tool]]
(**Agreed**), and states how the CheckExecution state machine of that facet
reads with it. Terms are those of [[domain-model-glossary]], with the
changes D-046 and
[[D-047-one-protobuf-family-carries-traces-evidence-vectors-and-journals]]
make to it: CounterexamplePolicy, Keeping policy and Derived trace are void;
`KeepsTrace(m, c)` holds exactly for a check expecting a violation.

## Aggregate: KeptCounterexample (root: KeptCounterexample)

**Identity.** The check id; the file `counterexamples/<check id>.json`, a
`Counterexample` message of `<name>.evidence.v0`. **Consistency boundary.**
One file and the rule for writing it. It stays a separate aggregate (DM-3 of
[[domain-model]]): it is committed, outlives every run, and its write rule
is its own invariant.

| Field | Kind |
|---|---|
| provenance: model, check id, configuration, module, sources with sha256, tool with version, sha256 and banner, image, platform | value (`Provenance`) |
| kind, claim | value (copied from the check when written) |
| options the tool ran with (workers, fingerprint, seed, Apalache options) | value |
| regression key: observed class, violated property names, state counts, trace length | value (`key`) |
| trace: states in full, actions, loop, stuttering, values in canonical form | value (`Trace` of `<name>.trace.v0`) |

### Invariants

| ID | Invariant | Severity |
|---|---|---|
| INV-00032 | [[INV-00032-a-kept-counterexample-is-written-only-by-the-tool-on-request-or-on-an-unexpected-violation]] | critical |
| INV-00033 | [[INV-00033-every-expected-violation-keeps-its-counterexample-and-no-policy-is-declared]] | high |
| INV-00034 | [[INV-00034-a-kept-counterexample-must-match-the-run-structurally-unless-it-is-rewritten]] | critical |

### Commands (issued by a JudgedRun, never by a person directly)

| Command | Actor | Preconditions | Postconditions | Emits |
|---|---|---|---|---|
| CompareKept | JudgedRun | the check expects a violation; its outcome matched; no update request | `MATCHED` when `key` and the canonical trace are equal; `DIFFERED` with the key field or the first state that differs; `MISSING` when no file exists; the check fails on `DIFFERED` and `MISSING` ([[D-039-a-missing-or-unowned-kept-counterexample-is-a-failure]]) | KeptCounterexampleMatched, KeptCounterexampleDiffered or KeptCounterexampleMissing |
| RewriteKept | JudgedRun under UpdateKeptCounterexamples | as CompareKept, but with the update request | the file holds this run's counterexample | KeptCounterexampleRewritten |
| RecordUnexpected | JudgedRun | the check expects a holding outcome; the tool reported a violation; the check's verdict is `FAIL` | the file holds this run's counterexample; the run fails; the file is an orphan until the author owns or removes it | UnexpectedViolationRecorded |

`KeptComparison` gains the value `RECORDED` for the third command, beside
`NOT_APPLICABLE` (a holding check whose outcome matched), `MATCHED`,
`DIFFERED`, `MISSING` and `REWRITTEN`.

### State machine

```mermaid
stateDiagram-v2
  [*] --> Absent
  Absent --> Written : RewriteKept
  Absent --> Absent : CompareKept (MISSING, the check fails)
  Absent --> Orphaned : RecordUnexpected (the run fails)
  Written --> Written : CompareKept (MATCHED)
  Written --> Differing : CompareKept (DIFFERED, the check fails)
  Differing --> Written : RewriteKept
  Differing --> Differing : CompareKept (still DIFFERED)
  Written --> Orphaned : the check is removed, renamed, or changed to expect a holding outcome
  Orphaned --> Written : the author makes the check an expected violation of kind FINDING with a notes reference
  Orphaned --> [*] : the author deletes the file
```

`Orphaned` is a validation finding (D-039) and blocks every judged run of
the model
([[D-040-a-judged-run-starts-only-on-a-valid-model-and-runs-on-a-snapshot]]).
The tool never deletes a kept file. The transition from `Orphaned` to
`Written` is a manifest edit, not a tool action: once the check expects the
violation, the next CompareKept finds the file and compares it.

## How the CheckExecution machine of [[domain-model-judging]] reads

Three transitions of that diagram change under D-046:

- `Matched --> Comparing` holds for every check expecting a violation
  ("policy keeps traces of this kind" reads "the check expects a
  violation"); `Matched --> Judged_PASS` directly is the holding checks'
  path.
- `Observed --> Judged_FAIL : outcome does not match` gains a side effect
  when the check expected a holding outcome and a violation was observed:
  RecordUnexpected writes the file before the verdict.
- `Observed --> Judged_FAIL` is also taken when the check expects `HOLDS`
  and the tool reports zero distinct states (rule R32 of
  [[product-specification-counterexample-rules]]), with the reason that no
  state was distinguished; the outcome reader supplies the counts, the
  judge applies the rule.

Nothing else in the machine changes: no transition leaves a judged state,
and nothing turns `FAIL` or `INCONCLUSIVE` into `PASS` within a run.

## Evidence

- The owner's brief of 2026-11-10, as recorded in D-046 and D-047.
- apme `master` `8f3a049`, `internal/tlamodels/check/run.go:72-93` (a
  package is compared only after the outcome matched) and
  `internal/tlamodels/counterexample/counterexample.go:131-154` (missing and
  differing packages fail the check; `--update-packages` rewrites).
- apme `master` `b57c255`, `proto/apme/tlamodels/v1/counterexample.proto`
  (the package form the `Counterexample` message is a superset of).
