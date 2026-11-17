---
note_id: "20261031150000117"
created: 2026-10-31
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-017"
status: accepted
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-017: A TLC check names a configuration file on disk; the first manifest version has no constant inheritance

## Decision

- A TLC check names its `.cfg` file; the configuration on disk is the single
  source of its constants, invariants and properties.
- The first version of the manifest has no `base` chains, no per-check
  constant overrides and no property lists.

## Rationale

Configurations on disk are the practice of `tlaplus/Examples`, nomos and the
devbox prototype; TLC, Apalache (`--config`) and every editor read them
directly. A property list kept in the manifest beside the configuration is
the duplication nomos records as a trap that once produced a false record
(`§property`). Rival considered: apme's rendering of configurations from
inherited bases, which writes 157 configurations from far fewer lines — but
it is one repository's extension, and its value is a matter for apme's
migration. What would overturn it: apme's migration showing the committed
rendered configurations cannot be maintained by hand.

## Consequences

- apme's migration commits the configurations `tlam render` already writes
  to `.build/cfg/`, or proposes inheritance as a successor of this decision.
- Rule R7 of [[product-specification-model-rules]] checks `violates` against
  the configuration.

## Sources

- nomos `51455e1`, `tla/skeleton/CHECKLIST.md` `§property`.
- apme `master` `8f3a049`, `tla-models/README.md` (rendering) and
  `catalogue.proto` (`Base`).
- `tlaplus/Examples` `manifest-schema.json`, fetched 2026-10-31.
