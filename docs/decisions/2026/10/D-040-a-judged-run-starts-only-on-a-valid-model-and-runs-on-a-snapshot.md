---
note_id: "20261031200300040"
created: 2026-10-31
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-040"
status: accepted
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-040: A judged run starts only on a model that validates, and runs every check on one snapshot of its sources

## Decision

- The `check` command validates the model first, with every rule
  validation applies; on any finding it runs no check, reports the findings
  and exits with the invalid-manifest code.
- A judged run copies the model's sources (modules, configurations, source
  dependencies) once into its scratch directory and runs every selected
  check on that copy; the tools never run on the working tree.

## Rationale

[[INV-00003-every-check-declares-exactly-one-expected-outcome]] says a
manifest breaking the rules is refused "before anything runs", and a check
judged under a broken manifest — a violation naming a property its
configuration does not check, an unresolvable module — gives a verdict on
the wrong question. Validating only the selected checks would let
`check counter.mutex` pass while the manifest is invalid, which a reader of
the record cannot see. The snapshot keeps an edit during a long run from
reaching checks that have not started, as apme's runner does, and gives
tlapm a place for its `.tlacache` under `.build/`
([[D-029-pass-through-adds-a-fixed-documented-set-of-defaults]]). Rivals
considered: validate only the selected checks (cheaper, but a green record
over an invalid manifest); run on the working tree (tools' implicit output
and mid-run edits reach the model directory). What would overturn it:
validation of a large model taking long enough that the cheap CI tier
cannot afford it, which is the performance horizon's question.

## Consequences

- The JudgedRun state machine of [[domain-model-judging]]: `Requested`
  leads to `Refused` on any finding.
- [[INV-00011-a-judged-run-writes-only-under-the-scratch-directory]] holds
  by construction for everything the tools write.

## Sources

- apme `master` `8f3a049`, `internal/tlamodels/check/run.go:70-77` and
  `RunAll` (one snapshot of the model's modules per run).
