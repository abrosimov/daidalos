---
note_id: "20261031150000122"
created: 2026-10-31
language: en
type: meta
subtype: decision
retention: buried
aliases:
  - "D-022"
status: superseded
supersedes: []
superseded_by:
  - "[[D-034-the-registry-states-which-tools-each-library-serves]]"
authorship: agent
assistant: claude-fable-5-1
---
# D-022: A model references a library by its registry name; the image provides every registry library

## Decision

- The registry is a text-protobuf file in this repository: per library, its
  name, its source among the pins, and the modules it provides.
- A manifest declares the libraries it uses beyond the standard modules by
  registry name in `libraries`.
- The image puts every registry library on every tool's search path, and
  Community Modules on TLC's classpath; a judged run refuses a module that
  resolves to an undeclared library.
- A model never vendors a registry module and never names a module of its
  own like one.

## Rationale

The owner decided the registry
([[D-006-standard-modules-first-and-a-library-registry]]); naming entries
keeps a model's dependencies in its manifest, where a reader and the future
CLI find them. Rivals considered: paths to jars or directories in the
manifest (ties a model to one machine's layout, as `tlaplus/Examples`' CI
flags do); vendored copies (drift from the pinned release); no declaration,
everything on the path (works, but hides which models depend on what).
What would overturn it: a library that cannot be put on the path of every
tool at once.

## Consequences

- [[product-specification-libraries]]; rules R19 to R22 of
  [[product-specification-model-rules]].

## Sources

- `tlaplus/CommunityModules` README, fetched 2026-10-31.
- Apalache `docs/src/apalache/running.md` §3, fetched 2026-10-31.
- `tlaplus/Examples` `.github/workflows/CI.yml`, fetched 2026-10-31.
