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

daidalos fetches and verifies the pinned tools; `doctor` reports a host;
`parse`, `translate --check`, `typecheck`, `simulate`, `coverage` and
`graph` run on the adopters' directories; `tier cheap` runs them by name.

## Scope

In: the pin reader and tool cache; `doctor`; the SANY, `pcal.trans`,
Apalache `typecheck`, TLC `-simulate`, `-coverage` and `-dump dot` adapters;
libraries on the classpath per the registry; a pull-request workflow shape
for an adopter. Out: `check`, judgement, counterexamples, TLAPS.

## Inputs

[[the-command-set]], [[distribution-and-pinning]].

## Checked by

- A committed PlusCal translation regenerates byte for byte; a hand edit
  between the markers is refused.
- Every module of both adopters parses.
- Simulation and coverage run on both directories on two cores inside a
  budget fixed at entry.
- `doctor` reports a host without Java and one with the wrong Java.

## Risks

An upstream republishes an asset under its tag: the pin carries the
reported identity too, and a mismatch is a refusal. Simulation finds a
violation early: reported as "violated under simulation", never as `holds`.

## Decision at entry

The tool cache location; whether simulation uses the exhaustive check's
configuration or one the manifest names.

## Entry work

Not yet written.
