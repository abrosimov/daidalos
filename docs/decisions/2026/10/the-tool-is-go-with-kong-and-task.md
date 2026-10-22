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

daidalos is Go. Kong parses the command line. Task is the single entry
point for the repository's own build, lint, test and release. No tooling in
another language.

## Consequences

- go-kdl2's conventions apply until a decision says otherwise: hermetic
  tooling under `.hermetic/`, pinned `golangci-lint`, testify `require`,
  rapid properties.
- apme's `tlam` is the first source of code; nomos's scripts are evidence of
  practice.

## Evidence

The owner's task statement of 2026-10-22, § "What I have decided".
