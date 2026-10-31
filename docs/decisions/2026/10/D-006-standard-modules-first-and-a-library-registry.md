---
note_id: "20261031150000106"
created: 2026-10-31
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-006"
status: accepted
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-006: The standard modules are used as far as they go, and the repository keeps a registry of libraries

## Decision

The standard modules are used as far as they go. The repository keeps a
registry of known libraries worth using: the standard modules, Community
Modules, the Apalache modules and the TLAPS library.

## Rationale

The owner's decision. A registry makes a model's dependencies explicit and
lets the image and the future CLI provide exactly the same modules.

## Consequences

- [[product-specification-libraries]] and
  [[D-022-libraries-are-referenced-by-registry-name]].

## Sources

- Owner's plan prompt `tla-toolkit-plan-prompt.md` (iCloud Drive, read
  2026-10-31), "What I have decided", item "Libraries".
