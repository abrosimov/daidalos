---
note_id: "20261031150000102"
created: 2026-10-31
language: en
type: meta
subtype: decision
retention: buried
aliases:
  - "D-002"
status: superseded
supersedes: []
superseded_by:
  - "[[D-069-every-format-is-declared-in-protobuf-and-a-file-whose-comments-must-survive-is-jwcc]]"
authorship: agent
assistant: claude-fable-5-1
---
# D-002: Every data format the tool reads or writes is declared in protobuf

## Decision

Every data format the tool reads or writes is declared in protobuf. A file
people edit is text protobuf, laid out by a formatter. A file a program
writes is protobuf JSON in a stable layout.

## Rationale

The owner's decision, carried over from apme, where it replaced TOML and
hand-coded shapes: text protobuf keeps comments, which a configuration that
explains its choices needs; protobuf JSON is what other tools read; the
writer owns the layout because the libraries vary their whitespace on
purpose (apme `master` `8f3a049`,
`docs/decisions/2026/10/every-data-format-is-declared-in-protobuf-and-a-file-on-disk-is-its-representation.md`).

## Consequences

- The manifest, the pins and the library registry are text protobuf; the
  record of a run and a kept counterexample are protobuf JSON
  ([[product-specification-model-directory]]).
- The future CLI reads the same files through the same generated types.
- The schemas are versioned packages
  ([[REQ-00029-the-manifest-schema-is-versioned-and-strict]]).

## Sources

- Owner's plan prompt `tla-toolkit-plan-prompt.md` (iCloud Drive, read
  2026-10-31), "What I have decided", item "Formats".
