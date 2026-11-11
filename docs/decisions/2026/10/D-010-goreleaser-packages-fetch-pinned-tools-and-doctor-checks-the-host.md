---
note_id: "20261031150000110"
created: 2026-10-31
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-010"
status: accepted
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-010: GoReleaser packages the CLI, which fetches the pinned tools itself, and `doctor` checks the host

## Decision

For use without Docker, GoReleaser builds the CLI for Linux and macOS. The
CLI fetches the pinned tools itself, verifies them by sha256, and has a
`doctor` command that checks the host.

## Rationale

The owner's decision: the tool must also run where Docker is not available
or not wanted.

## Consequences

- A later horizon, outside the first product
  ([[D-013-the-first-product-is-the-image-the-template-and-the-rules]]).
- Shaping the first product now: the pins are a protobuf file the image build
  and the future CLI both read
  ([[D-023-tools-are-pinned-in-one-file-and-mirrored]]), and the image's
  entrypoint is the seed of the CLI
  ([[D-014-the-image-entrypoint-is-a-small-go-binary]]).
- Concern raised: the same arm64 gap applies to the CLI on Linux arm64 hosts.

## Sources

- Owner's plan prompt `tla-toolkit-plan-prompt.md` (iCloud Drive, read
  2026-10-31), "What I have decided", item "Distribution", "Packages".
