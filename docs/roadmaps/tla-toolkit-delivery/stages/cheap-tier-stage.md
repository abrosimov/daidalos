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
# Stage 02 — The cheap tier: pins, doctor, parse, translate, typecheck, simulate, coverage

## Objective

At the end of this stage daidalos fetches the pinned tools and verifies
them by sha256, `doctor` reports a host, and the five cheap-tier commands
run on apme's and nomos's directories: parse with SANY, check and refresh
the PlusCal translation, typecheck with Apalache, simulate with TLC, and
report action coverage. `dot` graphs are produced for release.

## Scope

In:

- the pin file read and the tools materialised under the directory's
  cache, as apme's `pins` package does, with the rolling-asset pin by
  digest and calver that nomos needs
- `doctor`
- the adapters: SANY, `pcal.trans` with the byte-for-byte currency check,
  Apalache `typecheck`, TLC `-simulate` and `-coverage`, `-dump dot`
- the `tier` command running the cheap tier by name from the manifest
- the Community Modules on the classpath where the registry says so

Out:

- TLC and Apalache `check`; outcome judgement; counterexamples
- TLAPS

## Deliverable

The adapters, `doctor`, `tier cheap`; a CI workflow shape for a consuming
repository's pull requests.

## Inputs from the concept

[[the-command-set]]; [[distribution-and-pinning]] (the pin file and
`doctor`); [[a-cheap-tier-per-pull-request-and-a-full-tier-weekly]].

## Ordering

Waits on the schema. The check stage waits on it.

## How the result is checked

- nomos's translation check reproduced: the same four modules regenerate
  byte for byte, and a hand edit between the markers is refused.
- apme's `parse` reproduced on its 34 modules.
- Simulation and coverage run on both directories on a two-core runner
  inside a budget the stage fixes at entry.
- `doctor` on a host without Java and on one with the wrong Java reports
  both.

## What it risks

- Upstream republishes `v1.8.0` under the same tag and the digest pin fails
  for nomos. Mitigation: the pin carries digest and calver, and the upgrade
  command records both; a mismatch is a refusal, as apme's runner does.
- Simulation finds a violation the exhaustive check would find later: the
  cheap tier then reports a real finding early, which is the point, but the
  outcome vocabulary must say "violated under simulation" and not "holds".

## Entry work

Not yet written. At entry: the decision on the tool cache location and on
whether the cheap tier runs TLC simulation from the same configuration as
the exhaustive check or from one the manifest names.

## Completion evidence at roadmap level

The checks above pass on both directories; the owner has the word.

## Evidence

- nomos `tla/scripts/check-translations.sh` and `setup.sh` at `73ce4f8`.
- apme `internal/tlamodels/pins/pins.go` at `32563c1`.
