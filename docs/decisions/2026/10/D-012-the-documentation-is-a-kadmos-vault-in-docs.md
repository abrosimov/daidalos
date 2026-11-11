---
note_id: "20261031150000112"
created: 2026-10-31
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-012"
status: accepted
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-012: The repository's documentation is a Kadmos vault in `docs/`

## Decision

The repository's documentation is a Kadmos vault in `docs/`, selected by the
root `.vault-root`, as in apme.

## Rationale

The owner answered the plan prompt's documentation question; the vault exists
and this specification is written into it.

## Consequences

- The product specification is the concept package
  [[formal-verifier]]; requirements, decisions and open questions are notes
  of their homes (`PROJECT_AGENTS.md`).
- Code anchors from this repository's files name notes of this vault.

## Sources

- The caller's brief of 2026-10-31: "The documentation question is
  answered: the docs are a kadmos vault in `docs/`."
- `docs/PROJECT_AGENTS.md` and the root `.vault-root` of this repository,
  2026-10-31.
