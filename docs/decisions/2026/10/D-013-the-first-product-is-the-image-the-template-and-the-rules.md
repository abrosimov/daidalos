---
note_id: "20261031150000113"
created: 2026-10-31
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-013"
status: accepted
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-013: The first product is the image, the template directory and the rules

## Decision

The first working product is exactly three things:

1. a public Docker image that contains the verifiers and runs one or another
   of them against a mounted model directory, for `linux/amd64` and
   `linux/arm64`, with pinned tool versions verified by sha256;
2. a template directory for one model: its layout and its manifest, which
   the image and future tooling read;
3. the rules for creating a model in that layout.

Out of scope, as later horizons: the Go CLI that fetches tools itself,
GoReleaser packages, `doctor`, the two CI tiers, performance work on apme's
PC-00011, and the migration of apme and nomos.

## Rationale

The owner's narrowing of the plan prompt's scope to a product that can be
finished and used first.

## Consequences

- The concept package [[formal-verifier]] specifies only these three; each
  later horizon is named once with the constraint it puts on them.
- [[D-007-ci-runs-a-cheap-tier-per-pull-request-and-a-full-tier-weekly]] and
  [[D-010-goreleaser-packages-fetch-pinned-tools-and-doctor-checks-the-host]]
  stand and wait.

## Sources

- The caller's brief of 2026-10-31, relaying the owner: "The owner has now
  narrowed the first working product to three things."
- Owner's plan prompt `tla-toolkit-plan-prompt.md` (iCloud Drive, read
  2026-10-31), for the scope it narrows.
