---
note_id: "20261031150000116"
created: 2026-10-31
language: en
type: meta
subtype: decision
retention: buried
aliases:
  - "D-016"
status: superseded
supersedes: []
superseded_by:
  - "[[D-070-a-model-is-one-unit-directory-under-tla-named-after-its-main-module-and-daidalos-init-creates-one]]"
authorship: agent
assistant: claude-fable-5-1
---
# D-016: The manifest lists every file by path, and two directory names are reserved

## Decision

- Every module and configuration is listed in the manifest by its path
  relative to the manifest; the arrangement of subdirectories is free.
- Two names are reserved: `counterexamples/`, where kept traces live, and
  `.build/`, the scratch and results directory, never committed.
- The template ships the flat form: modules, configurations, `README.md` and
  the manifest side by side.

## Rationale

Listing paths is `tlaplus/Examples`' practice and makes apme's
`spec/`/`configs/`/`kernel/`/`probes/` and nomos's flat directories equally
valid without a migration of files. Rivals considered: a fixed tree (apme's
directories imposed on everyone, a layout only one source uses); discovery by
naming convention (the devbox prototype's `MC`/`Apa` prefixes, which break
the moment a model has two of either). Reserving `counterexamples/` keeps
apme's name; `.build/` is apme's scratch directory. What would overturn it:
a tool that needs a fixed tree to find files.

## Consequences

- Rule R3 of [[product-specification-model-rules]]: every listed file exists
  and every `.tla` and `.cfg` file is listed.
- [[REQ-00015-write-only-inside-the-model-directory-as-the-caller]].

## Sources

- `tlaplus/Examples` `manifest-schema.json`, fetched 2026-10-31.
- apme `master` `8f3a049`, `tla-models/README.md`; nomos `51455e1`, `tla/`.
