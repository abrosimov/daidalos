---
note_id: "20261031200300036"
created: 2026-10-31
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-036"
status: accepted
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-036: An expected outcome is either a holding outcome or a violation, and only a violation has a kind

## Decision

- A check's expected outcome is one value with two variants: a holding
  outcome (`HOLDS`, `PROVED`, `PARSES`, `TYPECHECKS`, `CURRENT`) or a
  violation (`INVARIANT_VIOLATED`, `PROPERTY_VIOLATED`, `DEADLOCK`,
  `ASSUMPTION_VIOLATED`, `ASSERTION_VIOLATED`), with the classes of
  [[D-028-the-expected-outcome-vocabulary-read-from-exit-code-and-report]].
- A violation carries a `kind` — `CONTRAST`, `FINDING`, `WITNESS` or
  `PROBE` — and, where D-028 requires it, `violates`. A holding outcome
  carries neither.
- The manifest has no `kind` value `PROPERTY`.

## Rationale

The drafted manifest ([[product-specification-model-directory]]) and D-028
keep `property` as the kind of a holding check. That value says nothing the
class does not: every holding check would carry it, and a check with
`HOLDS` and another kind would be a contradiction validation has to catch.
Dropping it removes one field value and one rule, and makes "a violation
must have a kind" a property of the type. apme already makes `property`
the default and never writes it, so its migration loses nothing. Rivals considered: keep `PROPERTY` and require it
with a holding outcome (one more rule for no information); make `kind`
optional everywhere (loses R8's requirement). What would overturn it: a
second kind of holding check that must be told apart, which would then be a
new value.

## Consequences

- [[INV-00026-a-check-is-well-formed-for-its-tool-and-mode]] states the
  variant rule.
- Rule R8 of [[product-specification-model-rules]] reads without its last
  sentence.
- The field difference is listed in [[domain-model-bridge]].

## Sources

- apme `master` `8f3a049`, `proto/apme/tlamodels/v1/catalogue.proto:61-63`
  (`kind`: "`property` (only with expect `holds`, and its default)").
- apme `8f3a049`, `tla-models/catalogue.txtpb`: no check writes
  `kind: "property"` (count 0), so apme already treats it as implied.
