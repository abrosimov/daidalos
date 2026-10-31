---
note_id: "20261031180300034"
created: 2026-10-31
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-034"
status: proposed
supersedes:
  - "[[D-022-libraries-are-referenced-by-registry-name]]"
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-034: A model references a library by registry name, and the registry states which tools each library's modules serve

## Decision

- The registry and the manifest's `libraries` field are as D-022 states:
  per library its name, its source among the pins and its modules; a model
  declares by name the libraries it uses beyond the standard modules; no
  model vendors or shadows a registry module.
- Each registry entry also states, per module, which tools resolve it: SANY
  and TLC for Community Modules, with TLC's Java overrides; Apalache for the
  Community Modules the pinned Apalache supports and for its own modules;
  TLAPS for its library. The lists are enumerated from the pinned artefacts
  at build.
- Validation refuses a check whose tool cannot resolve a module its model
  uses, naming the tool and the module.

## Rationale

D-022 put every library on every tool's search path. Apalache's module
lookup is fixed — working directory, the main file's directory, its own
library, the standard modules — since `TLA_PATH` was dropped in 0.23.0, and
it supports Community Modules by rewiring a subset of them. TLC's Java
overrides do nothing for TLAPS. So a model that `EXTENDS` a Community Module
can parse in SANY and run in TLC and still fail in Apalache, and validation
should say so before a run does. Rivals considered: D-022 as stated (the
failure appears only when the Apalache check runs); copying library modules
into every Apalache run's directory (runs Apalache on modules it does not
support, with confusing errors). What would overturn it: Apalache accepting
a library path again.

## Consequences

- [[product-specification-libraries]]'s statement that every library is on
  every tool's path holds for SANY and TLC only.
- [[INV-00021-every-module-reference-resolves-to-exactly-one-source]] is
  checked per tool.
- D-022 is superseded; its frontmatter names this decision.

## Sources

- Apalache `docs/src/apalache/running.md` (module lookup) and `CHANGES.md`
  (0.22.3, 0.23.0: `TLA_PATH` dropped, rewired Community Modules), fetched
  2026-10-31.
- `tlaplus/Examples` `.github/workflows/CI.yml`, as read by the
  specification ([[product-specification-research]]): library paths passed
  per tool.
