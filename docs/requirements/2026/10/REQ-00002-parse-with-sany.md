---
note_id: "20261031150000302"
created: 2026-10-31
language: en
type: note
subtype: requirement
retention: active
aliases:
  - "REQ-00002"
kind: functional
serves:
  - "[[formal-verifier#Mira the model author]]"
  - "[[formal-verifier#Petra the outside adopter]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by:
  - "registry-schema"
  - "first-registry"
  - "library-path"
  - "library-path-build"
authorship: agent
assistant: claude-fable-5-1
---
# REQ-00002 — Parse any module with SANY, with every registry library resolvable

## Need

Parsing is the cheapest check and the first one every model needs; a module
that uses Community Modules, Apalache or TLAPS modules fails to parse today
unless the user knows where those modules live
([[product-specification-libraries]]).

## Requirement

The SANY verifier parses a named module, resolving modules from the working
directory, the module's directory and every library of the registry, with no
flag from the user.

## Acceptance

| Given | When | Then |
|---|---|---|
| a module that `EXTENDS Naturals, SequencesExt, Apalache` | Mira runs the SANY verifier on it | it parses with no error |
| a module with a syntax error on line 12 | Mira runs the SANY verifier on it | SANY's error naming line 12 is shown and the exit status is SANY's failure status |
| a module that `EXTENDS Foo`, which exists nowhere | Mira runs the SANY verifier | SANY reports `Foo` as not found |

## Anchors

- [[D-006-standard-modules-first-and-a-library-registry]]
- [[D-022-libraries-are-referenced-by-registry-name]]
