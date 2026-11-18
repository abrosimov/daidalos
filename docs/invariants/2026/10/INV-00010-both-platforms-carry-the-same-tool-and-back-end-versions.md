---
note_id: "20261031180100010"
created: 2026-10-31
language: en
type: note
subtype: invariant
retention: active
aliases:
  - "INV-00010"
predicate: '∀ img ∈ I, x ∈ Components(img): version(img, amd64, x) = version(img, arm64, x) ∧ sourceRevision(img, amd64, x) = sourceRevision(img, arm64, x)'
severity: high
status: formal
supersedes: []
superseded_by: []
anchored_by:
  - "platforms-carry-the-same-versions"
  - "platform-reports-agree"
authorship: agent
assistant: claude-fable-5-1
---
# INV-00010 — Both platforms carry the same tool and back-end versions

## Statement

The `linux/amd64` and `linux/arm64` images of one version contain the same
version of every tool, library and proof back end; where one platform's
artefact is built from source, it is built from the same upstream source
revision and back-end versions as the other platform's artefact.

## Why it must hold

A verdict must not depend on the machine that produced it
([[REQ-00024-two-platforms-with-identical-tools]],
[[D-009-one-full-public-docker-image-for-amd64-and-arm64]]). An SMT solver
six years apart can prove different obligations, so a proof could pass on
one platform and fail on the other.
[[D-031-tlaps-for-arm64-uses-the-upstream-back-end-versions-built-from-source]].

## Violation signals

The tools report of one version lists a different version for any entry
between the two platforms; the template's records differ in anything but
the platform field.

## Evidence

- `tlaplus/tlapm` `deps/z3/Makefile` (fetched 2026-10-31): Z3 4.8.9, x86-64
  only. Z3 releases API (fetched 2026-10-31): `z3-5.3.3` is the newest with
  `arm64-glibc-2.38` builds.
