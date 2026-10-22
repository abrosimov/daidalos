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

daidalos drives SANY, TLC (`-simulate`, `-coverage`, `-dump dot`), the
PlusCal translator, Apalache (`typecheck`, `check`, `simulate`, `test`),
TLAPS and the Community Modules. PlusCal is used where it lets three to five
modules collapse into one and left out where it is overhead; every
translation is checked for currency. A registry names the libraries worth
using: the standard modules, the Community Modules, the Apalache modules,
the TLAPS library.

## Consequences

- One adapter per tool behind one interface: a check names tool and mode.
- The registry is a text-protobuf file that resolves module names to jars
  and warns on an unregistered library.

## Evidence

The owner's task statement of 2026-10-22, § "What I have decided".
