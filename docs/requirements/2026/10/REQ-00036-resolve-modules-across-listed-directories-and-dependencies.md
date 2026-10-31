---
note_id: "20261031180200036"
created: 2026-10-31
language: en
type: note
subtype: requirement
retention: active
aliases:
  - "REQ-00036"
kind: functional
serves:
  - "[[formal-verifier#Mira the model author]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by: []
authorship: agent
assistant: claude-fable-5-1
---
# REQ-00036 — Resolve modules across the listed directories and the source dependencies

## Need

[[D-016-the-manifest-lists-paths-and-two-directories-are-reserved]] makes
any arrangement of subdirectories valid, but the tools resolve `EXTENDS`
only from the working directory, the module's own directory and their
library paths. apme's 20 MC modules in `configs/` extend modules in `spec/`;
nomos's `process_hosting` extends four modules of sibling directories
([[domain-analysis-model-walkthrough]], gap G2).

## Requirement

In every judged run and in validation, a module resolves every module it
`EXTENDS` or `INSTANCE`s among the modules the manifest lists, in whatever
subdirectory, its declared source dependencies, the standard modules and the
declared libraries serving the check's tool; validation refuses two
candidates with the same module name.

## Acceptance

| Given | When | Then |
|---|---|---|
| `configs/MC_C1.tla` extends `spec/WorkflowVM.tla`, both listed | Mira runs a judged TLC check on `MC_C1` | it parses and runs |
| `spec/Graph.tla` and `probes/Graph.tla` both listed | Mira validates | validation refuses the duplicate name, naming both paths |
| a source dependency `../hosting_lifecycle/HostingLifecycle.tla` with the parent mounted | Mira runs a judged check | the dependency resolves |
| the same dependency with only the model directory mounted | Mira validates | validation reports the dependency as outside the mount, by path |
| a model module named `SequencesExt` | Mira validates | validation refuses it as shadowing a registry module |

## Anchors

- [[INV-00021-every-module-reference-resolves-to-exactly-one-source]]
- apme `master` `8f3a049`, `tla-models/configs/*.tla` (`EXTENDS` lines).
- nomos `51455e1`, `tla/process_hosting/manifest.txtpb:891-894`,
  `scripts/hosting_vectors.py` (`stage_sources`).
- Apalache `docs/src/apalache/running.md`, module lookup, fetched 2026-10-31.
