---
note_id: "20261110120000432"
created: 2026-11-10
language: en
type: note
subtype: invariant
retention: active
aliases:
  - "INV-00032"
predicate: '∀ m ∈ M, c ∈ Checks(m), w ∈ Writes(Kept(m, c.id)): w.exec.check = c ∧ ((w.run.update ∧ c.expect.class ∈ Violation ∧ Matches(w.exec)) ∨ (c.expect.class ∈ Holding ∧ w.exec.observed.class ∈ Violation ∧ w.exec.verdict = FAIL))'
severity: critical
status: checked
supersedes:
  - "[[INV-00013-a-kept-counterexample-is-written-only-on-explicit-request]]"
superseded_by: []
anchored_by:
  - "kept-counterexample-written-only-on-request-or-unexpected-violation"
authorship: agent
assistant: claude-fable-5-1
---
# INV-00032 — A kept counterexample is written only by the tool, on request or on an unexpected violation

## Statement

A file under `counterexamples/` is created or changed only by a judged run,
in two cases: the run carries the update request, the check expects a
violation and its outcome matched; or the check expects a holding outcome,
the tool reported a violation, and the check's verdict is fail. No run
without the request rewrites a matching check's file, and no hand writes
one.

## Why it must hold

A kept trace is evidence a decision cites; if a routine run or a hand edit
could rewrite it, a change in the evidence would pass unnoticed. The second
case is the one write the predecessor forbade and this standard needs: an
unexpected violation's trace is kept so that the red run leaves a fact the
author must own in the manifest or remove from the model
([[D-046-the-trace-of-every-expected-violation-is-kept-in-the-repository-and-written-only-by-the-tool]],
[[REQ-00038-keep-every-expected-violations-counterexample-and-compare-it-structurally]]).

## Violation signals

A change under `counterexamples/` in a commit whose run had no update
request and whose checks all matched; a kept file for a check that expects
a holding outcome which validation does not report as an orphan; a kept
file whose provenance names no run.

## Evidence

- apme `master` `8f3a049`, `AGENTS.md` and `tla-models/README.md`: only
  `--update-packages` rewrites a package.
- The owner's brief of 2026-11-10: the trace of an unexpected violation is
  written by the tool and validation sees it as an orphan.
