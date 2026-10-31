---
note_id: "20261031150000111"
created: 2026-10-31
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-011"
status: accepted
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-011: The repository is public

## Decision

The repository is public.

## Rationale

The owner's decision: the standard is meant for use beyond the owner's
projects.

## Consequences

- The image is publicly pullable ([[REQ-00028-anyone-can-pull-it]]).
- The repository needs a licence ([[OQ-002-the-licence]]) and a name
  ([[OQ-001-the-repository-name]]).
- Public repositories get free arm64 hosted runners on GitHub, which the
  image build uses ([[product-specification-image]]).

## Sources

- Owner's plan prompt `tla-toolkit-plan-prompt.md` (iCloud Drive, read
  2026-10-31), "What I have decided", item "Visibility".
