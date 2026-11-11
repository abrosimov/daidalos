---
note_id: "20261031180100013"
created: 2026-10-31
language: en
type: note
subtype: invariant
retention: buried
aliases:
  - "INV-00013"
predicate: '∀ m ∈ M, c ∈ Checks(m), w ∈ Writes(Kept(m, c.id)): w.run.update ∧ KeepsTrace(m, c) ∧ w.exec.check = c ∧ Matches(w.exec)'
severity: critical
status: superseded
supersedes: []
superseded_by:
  - "[[INV-00032-a-kept-counterexample-is-written-only-by-the-tool-on-request-or-on-an-unexpected-violation]]"
anchored_by: []
authorship: agent
assistant: claude-fable-5-1
---
# INV-00013 — A kept counterexample is written only by the tool, on explicit request

## Statement

A file under `counterexamples/` is created or changed only by a judged run
that carries the explicit request to update kept files, only for a contrast
or a finding of a model whose policy keeps traces, and only from a run of
that check whose verdict is pass.

## Why it must hold

A kept trace is evidence a decision cites; if a routine run or a hand edit
could rewrite it, a change in the evidence would pass unnoticed. apme's
rule: only `--update-packages` rewrites a package.
[[REQ-00021-keep-or-derive-counterexamples-by-declared-policy]].

## Violation signals

A change under `counterexamples/` in a commit whose run had no update
request; a kept file for a witness or a probe.

## Evidence

- apme `master` `8f3a049`, `AGENTS.md` and `tla-models/README.md`; 34 kept
  packages, matching its 20 contrasts and 14 findings.
