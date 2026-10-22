---
note_id: 20261022216102
created: 2026-10-22
language: en
type: note
subtype: roadmap-item
retention: active
status: planned
priority: high
roadmap: "[[plan]]"
stage_order: 2
depends_on:  - "[[standard-and-schema-stage]]"
fpf_patterns:
  - "SYSE.30"
  - "SYSE.31"
---
# Stage 02 — The cheap tier

## Objective

daidalos fetches the pinned tools and verifies them; `doctor` reports a
host; `parse`, `translate --check`, `typecheck`, `simulate`, `coverage` and
`graph` run on apme's and nomos's directories; `tier cheap` runs them by
name.

## Scope

In: the pin reader and tool cache with digest-and-calver pins; `doctor`; the
SANY, `pcal.trans`, Apalache `typecheck`, TLC `-simulate`, `-coverage` and
`-dump dot` adapters; Community Modules on the classpath per the registry;
a CI workflow shape for a consuming repository's pull requests. Out: `check`,
judgement, counterexamples, TLAPS.

## Inputs

[[the-command-set]], [[distribution-and-pinning]],
[[a-cheap-tier-per-pull-request-and-a-full-tier-weekly]].

## Checked by

- nomos's four modules regenerate byte for byte; a hand edit between the
  markers is refused.
- apme's 34 modules parse.
- Simulation and coverage run on both directories on two cores inside a
  budget fixed at entry.
- `doctor` reports a host without Java and one with the wrong Java.

## Risks

Upstream republishes `v1.8.0` and the digest fails: the pin carries calver
too and a mismatch is a refusal. Simulation finds a violation early: it is
reported as "violated under simulation", never as `holds`.

## Decision at entry

The tool cache location; whether simulation uses the exhaustive check's
configuration or one the manifest names.

## Entry work

Not yet written.
