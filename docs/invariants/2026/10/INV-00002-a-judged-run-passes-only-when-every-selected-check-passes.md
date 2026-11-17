---
note_id: "20261031180100002"
created: 2026-10-31
language: en
type: note
subtype: invariant
retention: active
aliases:
  - "INV-00002"
predicate: '∀ r ∈ R: r.succeeded ⇒ (Selected(r) ≠ {} ∧ ∀ e ∈ Exec(r): e.verdict = PASS)'
severity: critical
status: checked
supersedes: []
superseded_by: []
anchored_by:
  - "judged-run-passes-only-when-every-check-passes"
  - "a-failing-check-fails-the-judged-run"
authorship: agent
assistant: claude-fable-5-1
---
# INV-00002 — A judged run passes only when every selected check passes

## Statement

A judged run succeeds only when every check its patterns select has the
verdict pass; one fail or one inconclusive makes the run fail. A pattern
that selects no check is a failure of the run, not an empty success.

## Why it must hold

An inconclusive check is a check that did not show its claim; counting it
as success weakens the check to pass, which
[[D-008-every-check-declares-its-expected-outcome]] forbids. A pattern that
matches nothing after a rename would otherwise turn a gate green with
nothing run. [[REQ-00019-run-declared-checks-and-judge-their-outcomes]].

## Violation signals

The entrypoint's success exit code after a run whose record lists a fail or
inconclusive verdict, or lists no checks.

## Evidence

- apme `master` `8f3a049`, `cmd/tlam/main.go`: exit code 1 when any check
  failed; `results.proto` keeps `inconclusive` distinct from `pass`.
