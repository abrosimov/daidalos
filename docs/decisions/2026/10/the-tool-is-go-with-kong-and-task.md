---
note_id: 20261022211001
created: 2026-10-22
language: en
type: note
subtype: decision
retention: active
aliases:
  - "D-00001"
status: accepted
supersedes: []
superseded_by: []
fpf_patterns: []
---
# D-00001 — The tool is written in Go, with Kong for the command line and Task for the repository's own tasks

## Decision

daidalos is written in Go. Its command line is built on Kong. The repository's
own tasks (build, lint, test, release, the verification of its own fixtures)
run through Task as the single entry point. No tooling is written in another
language: no shell scripts beyond a bootstrap, no Python runner.

## Consequences

- The engineering conventions of go-kdl2 apply unless a later decision says
  otherwise: hermetic tooling under `.hermetic/`, strict `golangci-lint`
  pinned in the Taskfile, testify `require` as the only failure path, rapid
  properties for invariants.
- apme's runner `tlam` (Go, Kong) is the nearest existing instance and the
  first source of code; nomos's shell scripts are evidence of practice, not
  code to port.
- A reader who knows Task and Go can run everything; a reader who knows only
  Java and TLA+ needs the Docker image.

## Evidence

- The owner's task statement "Prompt: plan a TLA+ toolkit repository", received 2026-10-22, § "What I have decided": the points there are settled; a concern with one is raised in a sentence.
