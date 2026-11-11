---
note_id: "20261031200000004"
created: 2026-10-31
language: en
type: note
subtype: concept-detail
retention: active
concept: "[[formal-verifier]]"
status: wip
authorship: agent
assistant: claude-fable-5-1
source_refs:
  - "the domain analysis of formal-verifier, domain-analysis-verifier-behaviour.md (2026-10-31)"
  - "abrosimov/apme master 8f3a049, internal/tlamodels/check/run.go, internal/tlamodels/counterexample/counterexample.go, proto/apme/tlamodels/v1/results.proto"
fpf_patterns: []
---
# Domain model — Judging context

This facet of [[domain-model]] models the core context that enforces the
owner's discipline ([[D-008-every-check-declares-its-expected-outcome]]):
a judged run reads what each tool reported, compares it with what the check
declared, and gives pass, fail or inconclusive. It has two aggregates,
JudgedRun and KeptCounterexample, and one anti-corruption layer, the outcome
reader. Terms are those of [[domain-model-glossary]].

## Aggregate: JudgedRun (root: JudgedRun)

**Identity.** One per `check` command; it is not stored, its result is the
RunRecord. **Consistency boundary.** The selection, the source snapshot,
every CheckExecution and the record: the run's success is decided only when
every execution is judged ([[INV-00002-a-judged-run-passes-only-when-every-selected-check-passes]]).

```mermaid
classDiagram
  class JudgedRun {
    <<aggregate root>>
    ModelName model
    ModelStatus status
    Selection selection
    bool update
    SourceSnapshot snapshot
    string imageVersion
    string platform
    bool succeeded
  }
  class CheckExecution {
    <<entity>>
    CheckId check
    ExitStatus exit
    bool timedOut
    ObservedOutcome observed
    Verdict verdict
    KeptComparison kept
  }
  class ObservedOutcome {
    <<value object>>
    ObservedClass outcomeClass
    string[] named
    string message
    StateCounts counts
  }
  class Verdict {
    <<value object>>
    PASS_FAIL_INCONCLUSIVE value
    string reason
  }
  class RunRecord {
    <<value object>>
    protobuf JSON, byte-stable
  }
  JudgedRun "1" *-- "1..*" CheckExecution
  CheckExecution "1" *-- "0..1" ObservedOutcome
  CheckExecution "1" *-- "0..1" Verdict
  JudgedRun ..> RunRecord : writes
```

`ObservedClass` is the expected-outcome vocabulary of
[[D-028-the-expected-outcome-vocabulary-read-from-exit-code-and-report]]
plus `UNREAD` (exit status and report disagree, or the report is not one the
reader knows) and `ERROR` (an outcome outside the vocabulary: evaluation
failures, parse and configuration errors, a tool that could not start).
`KeptComparison` is `NOT_APPLICABLE`, `MATCHED`, `DIFFERED` (with the first
differing state), `MISSING` or `REWRITTEN`.

### The outcome reader (anti-corruption layer)

One reader per tool maps `(exit status, report)` to an ObservedOutcome. Its
table is D-028's "Observed when" column; the evidence per exit code and
message is [[domain-analysis-verifier-behaviour]]. The reader never sees the
check's declaration
([[INV-00006-a-violated-property-is-named-only-from-the-tools-report]]), so
it cannot fill in a name the tool did not print; a fixture per tool and
outcome, captured from the pinned builds, is its test (risk R2 of
[[domain-model]]). TLAPS's reader applies
[[INV-00022-a-proof-is-proved-only-with-no-failed-or-omitted-obligation]];
PlusCal's "reader" is the normalised comparison of
[[INV-00019-a-committed-pluscal-translation-regenerates-unchanged]].

### Invariants

| ID | Invariant | Severity |
|---|---|---|
| INV-00001 | [[INV-00001-a-check-passes-only-on-its-declared-outcome-and-property]] | critical |
| INV-00002 | [[INV-00002-a-judged-run-passes-only-when-every-selected-check-passes]] | critical |
| INV-00006 | [[INV-00006-a-violated-property-is-named-only-from-the-tools-report]] | critical |
| INV-00011 | [[INV-00011-a-judged-run-writes-only-under-the-scratch-directory]] | high |
| INV-00015 | [[INV-00015-a-held-model-carries-no-evidences-anchor-and-reports-as-held]] (label half) | high |
| INV-00016 | [[INV-00016-held-checks-run-and-are-judged-as-active-ones]] | high |
| INV-00018 | [[INV-00018-two-judged-runs-give-byte-identical-records]] | high |
| INV-00019 | [[INV-00019-a-committed-pluscal-translation-regenerates-unchanged]] | high |
| INV-00022 | [[INV-00022-a-proof-is-proved-only-with-no-failed-or-omitted-obligation]] | critical |
| INV-00023 | [[INV-00023-every-declared-construct-is-established-by-a-holding-check]] (run half) | medium |

### Commands

| Command | Actor | Preconditions | Postconditions | Emits |
|---|---|---|---|---|
| RunChecks | Mira, Otto, Petra; the release pipeline in the smoke suite | the model validates with no finding and a snapshot of its sources exists under scratch ([[D-040-a-judged-run-starts-only-on-a-valid-model-and-runs-on-a-snapshot]]); at least one pattern is given | every selected check has one verdict; the record is written under `.build/` or the caller's path; `succeeded` holds exactly as INV-00002 and INV-00023 say; under a keeping policy each contrast and finding was compared ([[INV-00030-a-kept-counterexample-must-match-the-run-unless-it-is-rewritten]]); derived traces and `dot` files are under `.build/` | JudgedRunStarted, then per check CheckObserved or CheckTimedOut, CheckJudged; RunRecordWritten; JudgedRunSucceeded or JudgedRunFailed; SelectionEmpty when no check matched |
| UpdateKeptCounterexamples | Mira | as RunChecks, with the update request; the model's policy is a keeping policy | as RunChecks, except that each selected contrast and finding whose outcome matched has its kept file rewritten from this run; no other kept file changes ([[REQ-00021-keep-or-derive-counterexamples-by-declared-policy]]) | as RunChecks, plus KeptCounterexampleRewritten per file |

An interrupted run (SIGINT or SIGTERM to the container) stops every
invocation's process group, writes no record and ends with 128 plus the
signal number; a partial record would read as a verdict on checks that did
not run (modeller judgement, D-027).

### Domain events

| Event | Triggered by | Fields |
|---|---|---|
| JudgedRunStarted | RunChecks | model, status, patterns, selected ids, update request, image version, platform |
| SelectionEmpty | RunChecks | patterns |
| CheckObserved | the invocation exited | check id, exit status, observed class, named properties, counts |
| CheckTimedOut | the check's deadline | check id, timeout |
| CheckJudged | CheckObserved or CheckTimedOut, and the kept comparison | check id, expected outcome, observed outcome, verdict, reason |
| RunRecordWritten | every check judged | path of the record |
| JudgedRunSucceeded / JudgedRunFailed | RunRecordWritten | failing, inconclusive and unestablished items |

### State machine: one CheckExecution

```mermaid
stateDiagram-v2
  [*] --> Selected
  Selected --> Running : invocation started with the check's deadline
  Selected --> Judged_FAIL : tool could not start (ERROR)
  Running --> TimedOut : deadline reached, process group stopped
  Running --> Observed : tool exited, report read
  TimedOut --> Judged_INCONCLUSIVE
  Observed --> Judged_FAIL : outcome does not match
  Observed --> Matched : outcome matches
  Matched --> Judged_PASS : no trace kept for this check
  Matched --> Comparing : policy keeps traces of this kind
  Comparing --> Judged_PASS : kept file equal, or rewritten on request
  Comparing --> Judged_FAIL : kept file differs or is missing
  Judged_PASS --> [*]
  Judged_FAIL --> [*]
  Judged_INCONCLUSIVE --> [*]
```

No transition leaves a judged state; nothing turns `FAIL` or `INCONCLUSIVE`
into `PASS` within a run.

### State machine: one JudgedRun

```mermaid
stateDiagram-v2
  [*] --> Requested
  Requested --> Refused : model has validation findings
  Requested --> Selecting : model valid, snapshot taken
  Selecting --> Failed : SelectionEmpty
  Selecting --> Running : one or more checks selected
  Running --> Aborted : interrupted by a signal
  Running --> Judged : every execution judged
  Judged --> Succeeded : record written, every verdict PASS, no unestablished construct when all checks were selected
  Judged --> Failed : record written, otherwise
  Refused --> [*]
  Failed --> [*]
  Aborted --> [*]
  Succeeded --> [*]
```

## Aggregate: KeptCounterexample (root: KeptCounterexample)

**Identity.** The check id; the file `counterexamples/<check id>.json` in
apme's package form ([[D-021-each-model-declares-its-counterexample-policy]]).
**Consistency boundary.** One file and the rule for writing it. It is a
separate aggregate because it is committed and outlives every run, and
because its write rule is its own invariant
([[INV-00013-a-kept-counterexample-is-written-only-on-explicit-request]]).

| Field | Kind |
|---|---|
| check id, kind, claim, tool | value (copied from the check when written) |
| run settings (workers, fingerprint, deadlock, Apalache options) | value |
| violated property as observed | value |
| trace (states, actions, variables, loop) | value |

### Invariants

| ID | Invariant | Severity |
|---|---|---|
| INV-00013 | [[INV-00013-a-kept-counterexample-is-written-only-on-explicit-request]] | critical |
| INV-00030 | [[INV-00030-a-kept-counterexample-must-match-the-run-unless-it-is-rewritten]] | critical |

### Commands (issued by a JudgedRun, never by a person directly)

| Command | Actor | Preconditions | Postconditions | Emits |
|---|---|---|---|---|
| CompareKept | JudgedRun | the check's outcome matched; the model keeps traces of the check's kind; no update request | MATCHED when the run's package equals the file byte for byte; DIFFERED with the first differing state; MISSING when no file exists ([[D-039-a-missing-or-unowned-kept-counterexample-is-a-failure]]) | KeptCounterexampleMatched, KeptCounterexampleDiffered or KeptCounterexampleMissing |
| RewriteKept | JudgedRun under UpdateKeptCounterexamples | as CompareKept, but with the update request | the file holds this run's package | KeptCounterexampleRewritten |

### State machine

```mermaid
stateDiagram-v2
  [*] --> Absent
  Absent --> Written : RewriteKept
  Absent --> Absent : CompareKept (MISSING, the check fails)
  Written --> Written : CompareKept (MATCHED)
  Written --> Differing : CompareKept (DIFFERED, the check fails)
  Differing --> Written : RewriteKept
  Differing --> Differing : CompareKept (still DIFFERED)
  Written --> Orphaned : the check is removed, renamed or no longer kept
  Orphaned --> [*] : file deleted by its author
```

`Orphaned` is a validation finding
([[D-039-a-missing-or-unowned-kept-counterexample-is-a-failure]]); the tool
never deletes a kept file.

## The run record

The RunRecord is Judging's Published Language for Otto, CI and the later CLI
([[REQ-00020-write-the-record-of-a-run]]). The model requires: the schema
version; the image version and platform; the banner of every tool the run
started; the model's name and status; per check in id order its id, tool,
mode, expected outcome, observed outcome (exit status, class, named
properties, the tool's message for outcomes outside the vocabulary), verdict
and reason, state counts and depth where reported, the kept comparison; and
the constructs no holding check establishes when every check was selected.
It carries no times and no absolute paths, so that
[[INV-00018-two-judged-runs-give-byte-identical-records]] can hold. apme's
`results.proto` already carries no times; it differs where the model
requires more: `violated` is one name where the model needs the set of named
properties (INV-00001 compares sets), there is no model status, image
version or platform, and its `notRun` status has no counterpart, since
nothing selected is skipped.

## Evidence

- apme `master` `8f3a049`, `internal/tlamodels/check/run.go:72-93` and
  `internal/tlamodels/counterexample/counterexample.go:131-154`: a package is
  compared only after the outcome matched; a missing or differing package
  fails the check; `--update-packages` rewrites it.
- apme `8f3a049`, `proto/apme/tlamodels/v1/results.proto` (fields of
  `CheckResult`), `counterexample.proto` (package form).
