---
note_id: "20261031150000301"
created: 2026-10-31
language: en
type: note
subtype: requirement
retention: active
aliases:
  - "REQ-00001"
kind: functional
serves:
  - "[[formal-verifier#Petra the outside adopter]]"
  - "[[formal-verifier#Otto the modelling agent]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by: []
authorship: agent
assistant: claude-fable-5-1
---
# REQ-00001 — Run a named verifier against a mounted directory

## Need

Petra and Otto have Docker and a model directory, and nothing else. They must
reach any of the bundled verifiers without knowing a JVM command line, a
classpath or an install path ([[product-specification-image]]).

## Requirement

One `docker run` of the image, with the mounted directory as the working
directory, runs the verifier its first argument names — SANY, TLC, the
PlusCal translator, Apalache or TLAPS — with every further argument passed
to it unchanged.

## Acceptance

| Given | When | Then |
|---|---|---|
| `Spec.tla` and `Spec.cfg` in the mounted directory | Petra runs the image with the TLC verifier and `-config Spec.cfg Spec.tla` | TLC runs on her files and prints its usual report |
| the same directory | Otto runs the image with the Apalache verifier and `check --length=5 Spec.tla` | Apalache runs on the same files |
| no arguments | Petra runs the image | it prints the list of verifiers and commands, each with one line of help, and exits with the usage code |
| a first argument that names no verifier or command, `tlcc` | Petra runs the image | it exits with the usage code and names the valid choices; no tool is started |

## Anchors

- [[D-014-the-image-entrypoint-is-a-small-go-binary]]
- [[D-004-the-tools-inside]]
