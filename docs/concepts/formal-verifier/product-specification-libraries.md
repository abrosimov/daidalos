---
note_id: "20261031150000007"
created: 2026-10-31
language: en
type: note
subtype: concept-detail
retention: active
concept: "[[formal-verifier]]"
status: wip
authorship: agent
assistant: claude-fable-5-1
source_refs:
  - "tlaplus/CommunityModules README and releases, fetched 2026-10-31"
  - "apalache-mc/apalache docs/src/apalache/running.md section 3, fetched 2026-10-31"
  - "tlaplus/Examples .github/workflows/CI.yml, fetched 2026-10-31"
fpf_patterns: []
---
# Product specification — the library registry

This note settles which libraries a model may use beyond its own modules,
how the image makes them available, and how a model names them. The rules
that apply it are R19 to R22 of [[product-specification-model-rules]].

**Agreed** ([[D-006-standard-modules-first-and-a-library-registry]]): the
standard modules are used as far as they go, and the repository keeps a
registry of known libraries worth using: the standard modules, Community
Modules, the Apalache modules and the TLAPS library.

## The registry

**Proposal** ([[D-022-libraries-are-referenced-by-registry-name]]). The
registry is a text-protobuf file in this repository, one entry per library:

| Entry | Name a manifest uses | Where its modules come from | Notes |
|---|---|---|---|
| Standard modules | none needed; always available | the pinned `tla2tools.jar` | `Naturals`, `Integers`, `Reals`, `Sequences`, `FiniteSets`, `Bags`, `RealTime`, `TLC` and the further modules the pinned jar ships; the registry enumerates them from the jar at build |
| Community Modules | `community-modules` | `CommunityModules-deps.jar` of the pinned release | Java overrides make TLC faster, so the jar is on TLC's classpath, not only on the search path |
| Apalache modules | `apalache` | `src/tla` of the pinned Apalache archive | `Apalache`, `Variants` and the others Apalache ships; SANY finds them only when the directory is on its path, which the prototype's skill works around by keeping `Apa<Spec>.tla` separate |
| TLAPS library | `tlaps` | the library directory of the pinned tlapm | `TLAPS` and its theorem modules |

Each entry records the version it was enumerated from and the module names
it provides, so validation can tell a missing declaration from a typo, and
so the future CLI can put exactly the same modules on a host's path.

## What the image does with it

- Every library in the registry is on every tool's module search path in
  every run, pass-through or judged: a pass-through user needs no flags
  ([[REQ-00002-parse-with-sany]]).
- A judged run additionally refuses a module that resolves to a library the
  manifest did not declare (R20), so that a model's dependencies are visible
  in its manifest.
- A module name that collides with a registry module is refused (R21):
  SANY's lookup order (working directory, the spec's directory, then the
  libraries) would otherwise let a model shadow a library silently.

## Later horizons

The registry is meant to grow: an entry is added when a library is worth
using across models. Adding one is a change of this repository with its own
pin, not a field in a model's manifest.

## Evidence

- `tlaplus/CommunityModules` README and release `202610262215`, fetched
  2026-10-31.
- Apalache `docs/src/apalache/running.md` §3, module lookup, fetched
  2026-10-31.
- `tlaplus/Examples` `CI.yml`: `parse_modules.py` is given the Apalache
  path, the tlapm library path and the Community Modules jar together.
- devbox-setup `e098863`,
  `roles/devbox/files/dot_ai/skills/tla-plus/SKILL.md` §5.
