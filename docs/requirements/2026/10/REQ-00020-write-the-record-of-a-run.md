---
note_id: "20261031150000320"
created: 2026-10-31
language: en
type: note
subtype: requirement
retention: active
aliases:
  - "REQ-00020"
kind: functional
serves:
  - "[[formal-verifier#Otto the modelling agent]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "run-record-schema"
  - "write-the-run-record"
  - "write-each-results-reach"
  - "each-finished-result-states-its-reach"
authorship: agent
assistant: claude-fable-5-1
---
# REQ-00020 — Write the record of a judged run

## Need

Otto's report and a later CI job both need a machine-readable result that
two runs of the same commit reproduce exactly; apme's results record is
such a file ([[product-specification-research]]).

## Requirement

Every judged run writes, under `.build/` or a path the caller names, a
record in protobuf JSON with a stable layout: the image version, each tool's
banner, and per check its id, model status, expected outcome, observed
outcome, violated property, judged result, and state counts and depth where
the tool reports them; ordered by id and carrying no times.

## Acceptance

| Given | When | Then |
|---|---|---|
| the template directory | Otto runs every check twice with the same image | the two records are identical byte for byte |
| a run of three checks, one failing | Otto reads the record | it lists three checks, the failing one with its expected and observed outcome |
| a held model | Otto reads its record | every check carries the model's status `HELD` |

## Anchors

- [[D-002-every-format-is-declared-in-protobuf]]
- [[REQ-00026-results-are-reproducible]]
