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
  - "Owner's dialogue of 2026-10-22 (Russian, not transcribed)"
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
declares. It runs every manifest at or below the node it is given; the tree above is
the model owner's, and the manifest and the directory of one body of
specification are the standard it publishes.
This package is the plan, `wip` until the owner releases it.

## Problem

[[three-runners-of-one-discipline-drift-apart]] (PC-00001),
[[a-full-gate-costs-more-than-a-runner-can-carry]] (PC-00002),
[[a-check-that-passes-for-the-wrong-reason]] (PC-00003).

## Settled

D-00001 to D-00008: Go with Kong and Task, protobuf formats, a
directory-scoped tool, six tools inside, two CI tiers, declared outcomes,
image and packages with `doctor`, a public repository. D-00009 and D-00010:
the vault and the roadmap rule. A check's "mode" is its expected outcome
plus its kind of claim, with the tool's own mode beside them.

## Work product

A release that runs the first adopters' gates and reports, for every check,
the outcome their own runners report today. Complete when their CI call
daidalos and their runners are removed.

## Facets

[[layout-and-manifest]], [[the-command-set]], [[cost-and-measurement]],
[[counterexamples]], [[distribution-and-pinning]], [[adopting-the-tool]].
Open: [[how-the-tool-keeps-derives-or-compares-counterexamples]],
[[which-licence-the-repository-carries]]. Stages: [[plan]].
