---
note_id: "20261031150000104"
created: 2026-10-31
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-004"
status: accepted
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-004: The tools inside are SANY, TLC, PlusCal, Apalache, TLAPS and Community Modules

## Decision

The tool contains SANY; TLC, including `-simulate`, `-coverage` and
`-dump dot`; the PlusCal translator; Apalache with `typecheck`, `check`,
`simulate` and `test`; TLAPS; and Community Modules.

## Rationale

The owner's decision. Together they cover parsing, explicit-state and
symbolic checking, simulation, coverage, proofs and the community's library.

## Consequences

- The image carries every one of them on both platforms
  ([[product-specification-image]]).
- TLAPS has no upstream build for Linux arm64
  ([[D-025-tlaps-for-arm64-is-built-from-source]],
  [[OQ-003-what-the-arm64-image-ships-if-tlaps-cannot-be-built-for-it]]).

## Sources

- Owner's plan prompt `tla-toolkit-plan-prompt.md` (iCloud Drive, read
  2026-10-31), "What I have decided", item "Tools inside".
