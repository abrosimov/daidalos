---
note_id: 20261023090001
created: 2026-10-23
language: en
type: note
subtype: decision
retention: active
aliases:
  - "D-00014"
status: proposed
supersedes: []
superseded_by: []
fpf_patterns:
  - "C.11"
---
# D-00014 — daidalos sets one line where the practices disagree, and adopters follow it

## Decision

Where [[formal-verification-methods-for-tla-work]] keeps the practices
apart, daidalos chooses one line and an adopter adapts to it rather than the
tool carrying every line:

- **Pins.** A tool is pinned by a release tag and the sha256 of its asset.
  A rolling tag whose asset is republished is not pinnable; such a tool is
  pinned to the last release with a fixed asset, or to a build daidalos
  mirrors under its own release. The owner decided this part on 2026-10-23.
- **PlusCal currency.** The committed translation must equal the regenerated
  one byte for byte; the translator's checksums are not consulted.
- **Liveness.** A liveness claim is established by TLC with fairness only.
  Apalache's temporal mode is reported under its own name and never as the
  same claim.
- **Symmetry.** `SYMMETRY` is admitted in a configuration that checks no
  temporal property; the validator refuses the pair.

## Consequences

- The manifest carries no switch between lines; `import` converts an
  adopter's practice into daidalos's and names what changed.
- An adopter that depended on a rolling asset moves to the fixed release at
  import; a result that differs between the two is a finding against the
  model or the tool, recorded in the equivalence table.

## Evidence

The owner's words of 2026-10-23 (Russian, not transcribed): daidalos builds
its own line and the others are adapted to it; the pin is release plus
digest. The disagreements themselves: [[formal-verification-methods-for-tla-work]].
