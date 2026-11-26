---
note_id: "20261118100000056"
created: 2026-11-18
language: en
type: meta
subtype: decision
retention: buried
aliases:
  - "D-056"
status: superseded
supersedes: []
superseded_by:
  - "[[D-072-the-manifest-declares-only-what-the-files-cannot-tell-and-unknown-keys-are-judged-by-revision]]"
authorship: agent
assistant: claude-fable-5-1
---
# D-056: The manifest schema reserves no field names, prefixes its enum values, and places resource limits on the check

## Decision

- `daidalos.model.v0` declares no `reserved` field name. A removed field
  such as `counterexamples` is simply absent, because Go's text-protobuf
  reader skips a reserved name silently and
  [[SC-00015-a-manifest-that-declares-a-counterexample-policy-is-refused]]
  needs the key refused.
- Enum values carry their enum's prefix (`TOOL_TLC`,
  `HOLDING_CLASS_HOLDS`), as the pins and registry packages of
  [[WS-00001-pins-and-library-registry-schemas-with-the-first-pins]] do and
  as buf's `STANDARD` lint requires; a manifest is more verbose than the
  illustrative one of [[product-specification-model-directory]].
- One `Mode` enum serves every tool, because `SIMULATE` belongs to TLC and
  Apalache alike; which tool offers which mode is a validation rule of
  [[WS-00009-validate-the-manifest-and-its-checks]]. `MODE_COVERAGE` exists
  as a name only, and every check in it is refused until
  [[OQ-005-whether-a-judged-coverage-check-only-reports-or-requires-every-action-reached]]
  is answered.
- The expected outcome is a nested message `expect { holding | violation }`
  ([[D-036-an-expected-outcome-is-a-holding-outcome-or-a-violation]]); a
  violation carries `class`, `violates` and `kind`. The field is named
  `class` after the glossary's `c.expect.class`.
- Resource limits stay flat on the check: `workers` for TLC only, `heap`
  for the JVM tools only, `timeout` for every tool. A TLC check that
  expects a violation runs with exactly one worker. Apalache's
  `deadlock` setting is `apalache.deadlock`, an optional bool whose
  `false` requires `deadlock_reason`
  ([[D-033-a-tlc-checks-deadlock-setting-lives-in-its-configuration]]
  for TLC); `TEST` carries `before`, `action`, `assertion` and `cinit`
  only.
- `project` is admitted on a witness check of TLC `EXHAUSTIVE`, TLC
  `SIMULATE`, Apalache `CHECK` or Apalache `SIMULATE` whose class is not
  `ASSUMPTION_VIOLATED`, as
  [[D-047-one-protobuf-family-carries-traces-evidence-vectors-and-journals]]
  asked to be settled; widening the list later is not a breaking change.
- The breaking-change check of
  [[REQ-00029-the-manifest-schema-is-versioned-and-strict]] runs `buf
  breaking` against the package as landed on `master`; its command is
  recorded beside the schema and becomes a Taskfile task in WS-00009.

## Rationale

The reader that refuses unknown keys is the only line of defence
[[INV-00033-every-expected-violation-keeps-its-counterexample-and-no-policy-is-declared]]
has at the parser, and a reserved name would open a hole in it. Prefixed
enum values and a single `Mode` enum follow the conventions the first
package set. Rivals considered: `reserved "counterexamples"` (silently
skipped by prototext); a `Mode` enum per tool (duplicates `SIMULATE` and
complicates the option tables); `outcome_class` instead of `class` (avoids
a keyword in Python and C++, but departs from the glossary). What would
overturn it: the owner preferring `outcome_class`, or a consumer in a
language where `class` is a hard error.

## Consequences

- The option table per tool and mode of
  [[D-038-a-check-carries-exactly-the-options-of-its-tool-and-mode]] is
  written out in the header of `manifest.proto` and is the rule WS-00009
  enforces.
- WS-00009 adds, beyond the schema: TLC `SIMULATE` requires `traces`
  (without it the check is always inconclusive); the formatter of every
  committed `.txtpb` is `txtpbfmt` as a tool dependency; a `proto:breaking`
  task.
- [[WS-00016-converter-conformance-vectors-and-the-vector-schema]] decides
  how a lasso trace (a `PROPERTY_VIOLATED` witness) is represented in a
  vector, which has no `loop_to`.
- The samples `refused-misspelt-expect.txtpb` and
  `refused-counterexamples-field.txtpb` are the inputs of
  [[SC-00014-a-misspelt-key-in-a-manifest-is-refused]] and SC-00015, which
  pass at user level when WS-00009 lands.

## Sources

- The executing agent's runs of 2026-11-17: a strict `prototext` reader
  reads `conformance.txtpb` (model `Counter`, 3 modules, 16 checks) and
  refuses the two samples with `(line 19:3): unknown field: expected` and
  `(line 9:1): unknown field: counterexamples`; `buf lint` and `buf format
  -d` clean; a `buf breaking` dry run refusing a retyped `heap`.
- `google.golang.org/protobuf@v1.36.12/encoding/prototext/decode.go:205`:
  a reserved field name is skipped without error.
- `apalache-mc/apalache` `main`, `TestCmd.scala`, fetched 2026-11-17: the
  options of `test`.
