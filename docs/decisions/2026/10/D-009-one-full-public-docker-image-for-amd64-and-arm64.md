---
note_id: "20261031150000109"
created: 2026-10-31
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-009"
status: accepted
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-009: One full public Docker image for linux/amd64 and linux/arm64

## Decision

The tool is distributed as one `full` Docker image with everything, TLAPS
included, for `linux/amd64` and `linux/arm64`, public. Its size is not a
concern yet.

## Rationale

The owner's decision. One image removes every host installation, which is
the hardest part for TLAPS and its back ends.

## Consequences

- [[product-specification-image]].
- Concern raised: TLAPS publishes no Linux arm64 build (`tlaplus/tlapm`
  release `1.6.0-pre`, assets `x86_64-linux-gnu` and `arm64-darwin` only,
  GitHub API 2026-10-31), so the arm64 image builds it from source
  ([[D-025-tlaps-for-arm64-is-built-from-source]]); the fallback if that
  fails within the appetite is
  [[OQ-003-what-the-arm64-image-ships-if-tlaps-cannot-be-built-for-it]].

## Sources

- Owner's plan prompt `tla-toolkit-plan-prompt.md` (iCloud Drive, read
  2026-10-31), "What I have decided", item "Distribution", "Docker image".
