---
note_id: "20261031180300028"
created: 2026-10-31
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-028"
status: proposed
supersedes:
  - "[[D-018-the-expected-outcome-vocabulary]]"
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-028: The expected-outcome vocabulary, and how each outcome is read

## Decision

A check's `expect` is one of the values below. The observed outcome is read
from the pair of the tool's exit status and its report, never from either
alone; when they disagree, the check fails and the record shows both.

| Value | Tools | Observed when |
|---|---|---|
| holds | TLC, Apalache | exit 0, no violation reported |
| invariant violated | TLC, Apalache | TLC exit 12 with `Invariant X is violated`; Apalache exit 12 with a state-invariant violation |
| property violated | TLC, Apalache | TLC exit 13 with a temporal, action or initial-state property message naming X; Apalache exit 12 with a temporal, action or trace invariant violation |
| deadlock | TLC, Apalache | TLC exit 11; Apalache exit 12 with a deadlock report |
| assumption violated | TLC | exit 10 with `Assumption X is false` |
| assertion violated | TLC, Apalache `test` | TLC exit 14; Apalache `test` exit 12 with the assertion reported violated |
| proved | TLAPS | tlapm run with `--strict` exits 0 |
| parses | SANY | SANY run with `-error-codes` exits 0 |
| typechecks | Apalache | `typecheck` exits 0 |
| current | PlusCal translator | the comparison of [[REQ-00037-translate-pluscal-without-touching-other-files-and-detect-stale-translations]] finds no difference |

- `violates` is required for invariant, property and assumption
  violations and for an Apalache test's assertion, and forbidden for
  deadlock and for a TLC assertion; the record keeps a TLC assertion's
  printed message.
- A violation passes only when the set of properties the report names is
  exactly `{violates}`
  ([[INV-00001-a-check-passes-only-on-its-declared-outcome-and-property]]).
- tlapm's `--strict` codes 10 (failed), 11 (incomplete: missing or omitted
  steps), 12 (no obligation) and 3 (internal error) are outcomes other than
  proved ([[INV-00022-a-proof-is-proved-only-with-no-failed-or-omitted-obligation]]).
- An outcome outside the vocabulary — TLC's postcondition or `_POSSIBLE`
  results on exit 10, evaluation failures 75 to 77, parse and configuration
  errors — is fail, with the tool's message in the record.
- `kind` (contrast, finding, witness, probe; property with holds) and the
  verdicts pass, fail and inconclusive (timeout only) are kept from D-018.
- Coverage has no value until
  [[OQ-004-how-a-judged-coverage-check-treats-actions-disabled-by-design]] is
  answered.

## Rationale

D-018 listed outcomes that the tools cannot report the way it assumed. TLC's
exit code 13 covers action properties as well as temporal ones and 10 covers
three conditions; Apalache exits 12 for every counterexample; SANY and tlapm
exit 0 on failure unless asked otherwise; and PlusCal's `assert` produces a
class (TLC 14) D-018 had no value for, although PlusCal is first-class
([[D-005-pluscal-is-first-class]]). The pair of exit status and message is
what apme's runner already reads for TLC. Rivals considered: the exit code
alone, as `tlaplus/Examples` maps it (cannot tell action from temporal
properties, misses 14); messages alone (an exit status that contradicts the
message would go unnoticed). What would overturn it: a tool version whose
messages no longer name the property, which the fixture suite on a pin
change shows.

## Consequences

- Rules R6 to R10 of [[product-specification-model-rules]] read with this
  vocabulary; [[REQ-00019-run-declared-checks-and-judge-their-outcomes]] and
  [[REQ-00031-check-with-apalache-naming-a-violation-only-when-the-report-identifies-it]]
  judge by it.
- A fixture per tool and per value, captured from the pinned builds, is part
  of the image's smoke suite.
- apme's `expect: "temporal"` maps to property violated; its action
  properties exit 13 under the 1.8.0 line, which apme's migration must check.
- D-018 is superseded; its frontmatter names this decision.

## Sources

- `tlaplus/tlaplus` master `090e85c`, `tlc2/output/EC.java`
  (`errorConstantToExitStatus`) and `MP.java`, fetched 2026-10-31.
- `apalache-mc/apalache` main, `ExitCodes.scala`, fetched 2026-10-31.
- `tlaplus/tlaplus` master, `tla2sany/drivers/SANY.java`,
  `SanyExitCode.java`, fetched 2026-10-31.
- <https://proofs.tlapl.us/doc/web/content/Documentation/Tutorial/Advanced_options.html>,
  fetched 2026-10-31.
- apme `master` `8f3a049`, `internal/tlamodels/tlc/tlc.go`,
  `internal/tlamodels/check/outcome.go`.
