---
note_id: "20261031150000103"
created: 2026-10-31
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-003"
status: accepted
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-003: The tool works on a directory it is pointed at and sets the standard for its layout and manifest

## Decision

The tool works on a directory it is pointed at and sets a standard for that
directory's layout and its manifest. Where a common practice exists, the
standard adopts it and extends it; it invents only where none exists.

## Rationale

The owner's decision. Three repositories already run models three ways; a
standard that adopts what exists lets each of them, and outside users of
`tlaplus/Examples`' conventions, move onto it without relearning.

## Consequences

- Every field of the manifest names its origin
  ([[product-specification-model-directory]],
  [[product-specification-practice-comparison]]).
- The image takes the model directory as a mount and nothing else
  ([[product-specification-image]]).

## Sources

- Owner's plan prompt `tla-toolkit-plan-prompt.md` (iCloud Drive, read
  2026-10-31), "What I have decided", item "Scope".
