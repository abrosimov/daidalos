---
note_id: "20261031180100005"
created: 2026-10-31
language: en
type: note
subtype: invariant
retention: active
aliases:
  - "INV-00005"
predicate: '∀ m ∈ M, c ∈ Checks(m): Named(c) ⇒ (ReportsName(c.tool, c.expect.class) ∨ SameClass(c) = {c.expect.violates})'
severity: critical
status: checked
supersedes: []
superseded_by: []
anchored_by:
  - "validation-requires-an-identifiable-violation"
authorship: agent
assistant: claude-fable-5-1
---
# INV-00005 — An expected violation is one the tool's report can identify

## Statement

A check that expects a named property to be violated is valid only when the
pinned tool's report can identify which property was violated under that
check's options. Where the tool cannot (Apalache with several `inv`
operators; TLC builds that do not name temporal properties), the check
declares only the one property whose violation it expects, among the
properties of that class.

## Why it must hold

If the report cannot say which property failed, a judge must either guess —
and a contrast can then pass on the wrong violation — or fail every such
check. Making identifiability a validation rule keeps
[[INV-00001-a-check-passes-only-on-its-declared-outcome-and-property]]
decidable. [[REQ-00031-check-with-apalache-naming-a-violation-only-when-the-report-identifies-it]].

## Violation signals

Validation accepts an Apalache contrast listing two invariants, or a judged
record names a violated property that the tool's output never printed.

## Evidence

- apme `master` `8f3a049`, `internal/tlamodels/apalache/apalache.go`
  (`InvariantName` names only a single invariant) and PC-00011 ("cannot tell
  apart the violations of several `--inv` arguments").
- apme `internal/tlamodels/tlc/testdata/tool_temporal.log:35-36`: TLC 2.19
  prints `Temporal properties were violated.` with no name.
