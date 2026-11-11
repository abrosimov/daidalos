---
note_id: "20261031150000118"
created: 2026-10-31
language: en
type: meta
subtype: decision
retention: buried
aliases:
  - "D-018"
status: superseded
supersedes: []
superseded_by:
  - "[[D-028-the-expected-outcome-vocabulary-read-from-exit-code-and-report]]"
authorship: agent
assistant: claude-fable-5-1
---
# D-018: The expected-outcome vocabulary

## Decision

A check's `expect` is one of:

| Value | Meaning | apme | tlaplus/Examples |
|---|---|---|---|
| holds | no declared property violated, no error | `holds` | `success` |
| invariant violated | a named invariant is violated | `invariant` | `safety failure` |
| property violated | a named temporal property is violated | `temporal` | `liveness failure` |
| deadlock | a deadlock is reached | `deadlock` | `deadlock failure` |
| assumption violated | an `ASSUME` fails | — | `assumption failure` |
| proved | every proof obligation is proved | — | (`proof` present) |
| current | the PlusCal translation regenerates byte for byte | — | — |
| parses / typechecks | SANY parses, or Apalache typechecks | — | — |

Every violation but a deadlock names its property in `violates`; every
violation carries a `kind`: contrast, finding, witness or probe. `property`
goes only with holds. The judged result of a check is `pass`, `fail` or
`inconclusive` (a timeout), as apme's results record has it.

## Rationale

apme's `expect` and `kind` already carry the owner's discipline
([[D-008-every-check-declares-its-expected-outcome]]); Examples' `result`
adds the assumption class, and the owner's tool list adds proofs, PlusCal
and typechecking. Rivals considered: Examples' `result` alone (no violated
property, and `unknown` allowed — both contrary to the owner's rule); a
boolean "must fail" as nomos's `*_expected_violation` (cannot tell an
invariant from a temporal property). What would overturn it: an outcome of
a listed tool that none of these values can state.

## Consequences

- Rules R6 to R10 of [[product-specification-model-rules]].
- [[REQ-00019-run-declared-checks-and-judge-their-outcomes]].

## Sources

- apme `master` `8f3a049`, `proto/apme/tlamodels/v1/catalogue.proto`,
  `results.proto`.
- nomos `51455e1`, `tla/skeleton/manifest.txtpb.template`.
- `tlaplus/Examples` `manifest-schema.json`, fetched 2026-10-31.
