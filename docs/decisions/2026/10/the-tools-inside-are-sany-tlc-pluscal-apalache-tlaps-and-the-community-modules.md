---
note_id: 20261022211004
created: 2026-10-22
language: en
type: note
subtype: decision
retention: active
aliases:
  - "D-00004"
status: accepted
supersedes: []
superseded_by: []
fpf_patterns: []
---
# D-00004 — The tools inside are SANY, TLC, PlusCal, Apalache, TLAPS and the Community Modules, and PlusCal is first-class

## Decision

daidalos drives SANY, TLC (including `-simulate`, `-coverage` and
`-dump dot`), the PlusCal translator, Apalache (`typecheck`, `check`,
`simulate`, `test`), TLAPS and the Community Modules. PlusCal is first-class:
it is used where it is useful, or where it lets three to five modules collapse
into one, and left out where it would be overhead; the tool checks that every
translation is current. The standard modules are used as far as they go, and
the repository keeps a registry of known libraries worth using: the standard
modules, the Community Modules, the Apalache modules and the TLAPS library.

## Consequences

- Each tool is one adapter behind one interface: a check names its tool and
  mode, and the runner knows how to build the command line, read the exit
  status and parse the output.
- The registry of libraries is a text-protobuf file the tool reads to resolve
  module names to jars or directories and to warn when a module is used that
  no registered library provides.
- TLAPS brings a tree of provers and Isabelle; the full image carries them
  and the packages fetch them on demand.

## Evidence

- The owner's task statement "Prompt: plan a TLA+ toolkit repository", received 2026-10-22, § "What I have decided": the points there are settled; a concern with one is raised in a sentence.
