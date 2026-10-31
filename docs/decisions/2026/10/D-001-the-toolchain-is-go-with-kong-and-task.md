---
note_id: "20261031150000101"
created: 2026-10-31
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-001"
status: accepted
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-001: The toolchain is Go, with Kong for the command line and Task for the repository's tasks

## Decision

The repository's tooling is written in Go. Its command line is parsed by
Kong, and the repository's own tasks run through Task. No tooling in another
language is added.

## Rationale

The owner's decision. apme reached the same rule after replacing a Python
runner: a second language is a second toolchain for every contributor and
for CI, and with every format in protobuf, Go reads the files through
generated types (apme `master` `8f3a049`,
`docs/decisions/2026/10/the-formal-models-toolchain-is-go-tla-and-a-taskfile.md`).
What would overturn it: a needed capability that has no workable Go route.

## Consequences

- The image needs something that selects a verifier; it is a Go binary
  ([[D-014-the-image-entrypoint-is-a-small-go-binary]]).
- The upstream tools keep their own languages (Java, Scala, OCaml); building
  TLAPS from source for arm64 runs their build systems inside the image build
  ([[D-025-tlaps-for-arm64-is-built-from-source]]). Concern raised: read the
  rule as covering this repository's own tooling, with any logic in the image
  build — such as verifying a sha256 — done by Go, not by shell.
- nomos's shell, Python and `perl` steps have no counterpart here; their
  checks become rules of the entrypoint
  ([[product-specification-model-rules]]).

## Sources

- Owner's plan prompt `tla-toolkit-plan-prompt.md` (iCloud Drive,
  `~/Library/Mobile Documents/com~apple~CloudDocs/`, read 2026-10-31),
  "What I have decided", item "Language and stack": "Go, with Kong for the
  command line and Task for the repository's own tasks. No tooling in
  another language."
