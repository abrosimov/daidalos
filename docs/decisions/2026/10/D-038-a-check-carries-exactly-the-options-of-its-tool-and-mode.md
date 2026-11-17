---
note_id: "20261031200300038"
created: 2026-10-31
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-038"
status: accepted
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-038: A check carries exactly the options of its tool and mode

## Decision

- Each pair of tool and mode allows and requires a fixed set of option
  fields: `config` for TLC only and always; `simulate` for TLC `SIMULATE`
  only, with `traces`, `depth` and a required `seed`; `dump_dot` for TLC
  `EXHAUSTIVE` only; `apalache` for Apalache only, its `test` fields for
  `TEST` only; `deadlock_reason` for TLC and Apalache only. Validation
  refuses a field outside the set and a missing required one.
- The Apalache options gain `temporal`, the temporal properties a check
  passes to Apalache, so that an Apalache check expecting
  `PROPERTY_VIOLATED` can name a property its run checks; Apalache's
  deadlock setting is `apalache.deadlock`.
- A check that expects a violation, and every TLC simulation, runs with
  exactly one worker.
- A check names only constructs the manifest declares.
- Every module declared PlusCal is the module of at least one translation
  check.

## Rationale

[[D-028-the-expected-outcome-vocabulary-read-from-exit-code-and-report]]
lets Apalache report a violated temporal property, and
[[INV-00004-an-expected-violation-names-a-property-its-run-checks]] requires
the property to be among those the run checks, but the drafted `apalache`
block ([[product-specification-model-directory]]) and apme's `Apalache`
message have no temporal list. With several TLC workers, which state is
found first, and so the trace and the state counts of a violation, is not
fixed (assumption A17 of [[domain-analysis]]), against
[[INV-00018-two-judged-runs-give-byte-identical-records]]; a simulation
without a seed is not reproducible at all. A construct name the manifest
does not declare is reported by
[[REQ-00035-report-constructs-no-holding-check-establishes]]. A PlusCal
module without a translation check is never compared, which skips
[[INV-00019-a-committed-pluscal-translation-regenerates-unchanged]] against
[[D-008-every-check-declares-its-expected-outcome]]. Rivals considered:
ignoring fields that do not apply (a typo then silently changes nothing);
a default seed (two models would share it unknowingly, and a reader cannot
see it in the manifest); several workers with a warning (a warning is not a
judgement).

## Consequences

- [[INV-00026-a-check-is-well-formed-for-its-tool-and-mode]] and
  [[INV-00028-the-pluscal-flag-matches-the-module-and-is-checked]].
- The tables of fields per tool and mode are part of the schema's
  documentation; the field differences are listed in [[domain-model-bridge]].
- Whether the pinned Apalache's `simulate` accepts a seed is not verified;
  until it is, the template has no Apalache `SIMULATE` check (risk R8 of
  [[domain-model]]).

## Sources

- apme `master` `8f3a049`, `proto/apme/tlamodels/v1/catalogue.proto`
  (`Apalache`: `init`, `next`, `inv`, `length`, `cinit`).
- [[domain-analysis-verifier-behaviour]], "Reproducibility".
