---
note_id: "20261031180100006"
created: 2026-10-31
language: en
type: note
subtype: invariant
retention: active
aliases:
  - "INV-00006"
predicate: '∀ r ∈ R, e ∈ Exec(r): ¬e.timedOut ⇒ (e.observed = Read(e.check.tool, e.exit, e.report) ∧ (((Disagree(e.check.tool, e.exit, e.report) ∨ e.observed.named = {}) ∧ Named(e.check)) ⇒ e.verdict = FAIL))'
severity: critical
status: checked
supersedes: []
superseded_by: []
anchored_by:
  - "readers-name-only-from-the-report"
authorship: agent
assistant: claude-fable-5-1
---
# INV-00006 — A violated property is named only from the tool's report

## Statement

The observed outcome of a check, its class and every violated property it
names, is read from what the tool itself printed and exited with; it is never
filled in from the check's declaration. When the report and the exit status
disagree, or the report names nothing, the record says so and the verdict
of an expected violation is fail.

## Why it must hold

A record that copies the expected property into the observed field makes
every expected violation look confirmed, which is the false pass the owner's
discipline exists to prevent
([[D-008-every-check-declares-its-expected-outcome]]).
[[REQ-00020-write-the-record-of-a-run]].

## Violation signals

A record's observed property that appears nowhere in the tool's captured
output; a mismatch fixture (exit 13 with an invariant message) judged pass.

## Evidence

- apme `master` `8f3a049`, `internal/tlamodels/tlc/tlc.go` (`Summarise`
  sets the violated name only from message 2110 or 2112).
