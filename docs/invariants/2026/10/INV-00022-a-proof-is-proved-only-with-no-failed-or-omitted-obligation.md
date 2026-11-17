---
note_id: "20261031180100022"
created: 2026-10-31
language: en
type: note
subtype: invariant
retention: active
aliases:
  - "INV-00022"
predicate: '∀ r ∈ R, e ∈ Exec(r): e.check.tool = TLAPS ∧ ¬e.timedOut ⇒ (e.observed.class = PROVED ⇔ e.tlapm.completed ∧ e.tlapm.failed = 0 ∧ e.tlapm.missing = 0 ∧ e.tlapm.omitted = 0 ∧ e.tlapm.selected ≥ 1)'
severity: critical
status: checked
supersedes: []
superseded_by: []
anchored_by:
  - "tlapm-reader-proves-only-a-complete-proof"
authorship: agent
assistant: claude-fable-5-1
---
# INV-00022 — A proof check is proved only when no obligation failed, was omitted or was missing

## Statement

A TLAPS check's observed outcome is proved only when tlapm completed with no
failed obligation, no missing or omitted step, and at least one obligation
selected; anything else is an outcome other than proved.

## Why it must hold

tlapm exits 0 on a completed run with failed obligations unless `--strict`
is given, and an omitted step is a skipped proof; reading either as proved
is the false pass [[D-008-every-check-declares-its-expected-outcome]]
forbids. [[REQ-00012-check-proofs-with-tlaps]],
[[D-028-the-expected-outcome-vocabulary-read-from-exit-code-and-report]].

## Violation signals

A judged proof check passes on a module containing `PROOF OMITTED` or a step
no back end proves.

## Evidence

- <https://proofs.tlapl.us/doc/web/content/Documentation/Tutorial/Advanced_options.html>
  (fetched 2026-10-31): exit codes 10, 11, 12 under `--strict`; 0 otherwise.
- <https://github.com/tlaplus/tlapm/issues/287> (fetched 2026-10-31).
