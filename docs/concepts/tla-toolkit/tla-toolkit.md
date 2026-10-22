---
note_id: 20261022215001
created: 2026-10-22
language: en
type: note
subtype: concept
retention: active
aliases:
  - "CONCEPT-00001"
status: wip
authorship: agent
assistant: claude
source_refs:
  - "Owner's task statement 'Prompt: plan a TLA+ toolkit repository', received 2026-10-22"
  - "Owner's dialogue of 2026-10-22 (Russian, not transcribed): Kadmos vault in docs, plan as the first phase, daidalos as the tool's repository"
fpf_patterns:
  - "C.22.2"
  - "C.11"
  - "SYSE.30"
  - "SYSE.31"
---
# The TLA+ toolkit

**daidalos** is one command-line tool, in Go, pointed at a directory of TLA+
models. It parses, checks PlusCal translations, typechecks, checks with TLC
and Apalache, simulates, measures coverage, draws state graphs, proves with
TLAPS, and judges every outcome against the one the directory's manifest
declares. The layout and the manifest are the standard it publishes. This
package is the plan, `wip` until the owner releases it.

## Problem

[[three-runners-of-one-discipline-drift-apart]] (PC-00001),
[[a-full-gate-costs-more-than-a-runner-can-carry]] (PC-00002),
[[a-check-that-passes-for-the-wrong-reason]] (PC-00003).

## Settled

D-00001 to D-00008 record the owner's points: Go with Kong and Task,
protobuf formats, a directory-scoped tool, the six tools inside, two CI
tiers, declared outcomes, image and packages with `doctor`, a public
repository. D-00009 and D-00010 add the vault and the roadmap rule. "Mode"
of a check is read as apme reads it: expected outcome plus kind of claim,
with the tool's own mode beside them. The repository is already named.

## Work product

A release whose image and packages run apme's 179 checks and nomos's 18
lanes with the outcomes each repository's runner reports today. Complete
when both repositories' CI call daidalos and their runners are removed.

## Facets

[[layout-and-manifest]], [[the-command-set]], [[performance-by-design]],
[[counterexamples]], [[distribution-and-pinning]],
[[migration-of-apme-and-nomos]]. Open:
[[how-the-tool-keeps-derives-or-compares-counterexamples]],
[[which-licence-the-repository-carries]]. Stages: [[plan]].

## Evidence

Read 2026-10-22: apme `model-toolchain-go` at `32563c1`; nomos at
`73ce4f8`; devbox-setup `dot_ai/skills/tla-plus`,
`agents/formal_model_writer.md`; go-kdl2 at `5c6ffd0`.
