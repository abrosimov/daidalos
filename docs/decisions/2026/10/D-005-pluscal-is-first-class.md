---
note_id: "20261031150000105"
created: 2026-10-31
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-005"
status: accepted
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-005: PlusCal is first-class

## Decision

PlusCal is used where it is useful, or where it lets three to five modules
collapse into one, and left out where it would be overhead.

## Rationale

The owner's decision. nomos uses PlusCal and checks that its translations are
current; apme left it out of its layered model as awkward for its marking and
journal (apme `master` `8f3a049`,
`docs/decisions/2026/10/the-model-is-composed-in-layers-and-checked-by-tlc-first-and-apalache-where-unbounded.md`).
Both choices fit the rule.

## Consequences

- Rules R14 to R18 of [[product-specification-model-rules]].
- [[REQ-00007-translate-pluscal-and-detect-stale-translations]].

## Sources

- Owner's plan prompt `tla-toolkit-plan-prompt.md` (iCloud Drive, read
  2026-10-31), "What I have decided", item "PlusCal is first-class".
