---
note_id: "20261031180100011"
created: 2026-10-31
language: en
type: note
subtype: invariant
retention: active
aliases:
  - "INV-00011"
predicate: '∀ x ∈ R ∪ ManifestRuns, f ∈ Written(x): (f ∈ Under(.build/) ∨ f ∈ Under(counterexamples/)) ∧ f ∉ ListedPaths(x.model) ∪ {manifest.txtpb}'
severity: high
status: checked
supersedes: []
superseded_by: []
anchored_by:
  - "validation-writes-only-under-the-scratch-directory"
  - "judged-run-writes-only-under-the-scratch-directory"
  - "judged-run-writes-only-the-kept-counterexamples-it-may"
  - "smoke-judged-run-writes-only-under-the-scratch-directory"
authorship: agent
assistant: claude-fable-5-1
---
# INV-00011 — A judged run writes only under the scratch directory

## Statement

A judged run, validation and every manifest-driven command create, change
or delete files only under the model's `.build/` directory, with one
exception: kept counterexamples under `counterexamples/`, under the
conditions of
[[INV-00013-a-kept-counterexample-is-written-only-on-explicit-request]].
Modules, configurations and the manifest are never written.

## Why it must hold

A checker that edits what it checks can make its own verdict true; and
stray tool output in the working tree is the nuisance nomos's `.gitignore`
exists for. [[REQ-00033-keep-implicit-tool-output-in-scratch-and-write-as-the-directory-owner]].

## Violation signals

`git status` in the model directory after a judged run shows a change
outside `.build/` and, when no update was requested, outside
`counterexamples/`.

## Evidence

- nomos `51455e1` working copy, 2026-10-31: `*_TTrace_*` files, `states/`
  and `.old` files left in model directories by the tools.
